package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func TestB525DeliveryLoad(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST") != "1" {
		t.Skip("opt-in B525 hardware test")
	}
	for _, mode := range []string{"baseline", "downloads"} {
		t.Run(mode, func(t *testing.T) {
			app := newDemoLocalSaveApp(t)
			app.stationConfig.Camera.Provider = "windowsmf"
			app.stationConfig.Camera.Device = "B525 HD Webcam"
			app.playerCountdown = time.Second
			app.playerInterval = time.Second
			var mu sync.Mutex
			var frames int
			var last, first time.Time
			var gap time.Duration
			app.publishSessionPreview = func(f sessionCameraPreviewFrame) {
				mu.Lock()
				defer mu.Unlock()
				now := time.Now()
				if last.IsZero() {
					first = now
				} else {
					gap = max(gap, now.Sub(last))
				}
				last = now
				b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(f.DataURL, "data:image/jpeg;base64,"))
				if err != nil {
					t.Error(err)
					return
				}
				cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
				if err != nil || cfg.Width != 1280 || cfg.Height != 720 {
					t.Error("bad preview")
					return
				}
				frames++
			}
			if mode == "downloads" {
				startSyntheticTraffic(t, app)
			}
			start := time.Now()
			started, err := app.StartPhotoSession()
			if err != nil {
				t.Fatal(err)
			}
			finishLocalSave(t, app, started)
			final := app.CurrentPhotoSession()
			data, err := os.ReadFile(final.OutputPath)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			t.Logf("elapsed=%v frames=%d span=%v maxGap=%v captures=%d saved=%d bytes", time.Since(start), frames, last.Sub(first), gap, final.Captured, len(data))
			if frames < 2 || final.DemoMode {
				t.Fatal("expected live preview and physical capture")
			}
		})
	}
}

// Generate traffic only for a synthetic finalized session. The real camera
// output is never eligible for a grant in this harness.
func startSyntheticTraffic(t *testing.T, app *App) {
	const id = "00000000000000000000000000000001"
	_, m := seedInterruptedWailsSession(t, app, id, session.PhaseOutputFinalized, app.playerShotCount, true)
	img := image.NewRGBA(image.Rect(0, 0, 2400, 1800))
	rand.New(rand.NewSource(42)).Read(img.Pix)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.OutputPath, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := delivery.OpenGrantStore(filepath.Join(t.TempDir(), "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := delivery.NewHTTPHandler(store, func(s, a string) (string, error) {
		if s != id {
			return "", delivery.ErrGrantUnavailable
		}
		return resolveGuestPhoto(app.workDir, app.outputDir, s, a)
	})
	if err != nil {
		t.Fatal(err)
	}
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	if err := handler.SetAllowedClientNetwork(network); err != nil {
		t.Fatal(err)
	}
	var count atomic.Int64
	var wg sync.WaitGroup
	stop := make(chan struct{})
	t.Cleanup(func() {
		close(stop)
		wg.Wait()
		t.Logf("verified=%d bytesPerPhoto=%d", count.Load(), buf.Len())
	})
	ready := make(chan struct{}, 4)
	for i := 0; i < 4; i++ {
		peer := fmt.Sprintf("192.168.1.%d:43210", 20+i)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = peer
			handler.ServeHTTP(w, r)
		}))

		wg.Add(1)
		go func() {
			defer wg.Done()
			defer server.Close()
			client := server.Client()
			client.Timeout = 10 * time.Second
			var token string
			for n := 0; ; n++ {
				select {
				case <-stop:
					return
				default:
				}
				if n%3 == 0 {
					_, next, e := store.Create(id, guestPhotoArtifactID, m.OutputPath, delivery.DefaultGrantTTL, time.Now())
					if e != nil {
						t.Error(e)
						return
					}
					token = next
				}
				resp, e := client.Get(server.URL + "/d/" + token)
				if e != nil {
					t.Error("loopback GET failed")
					return
				}
				if n == 0 {
					ready <- struct{}{}
				}
				var data bytes.Buffer
				chunk := make([]byte, 64<<10)
				for {
					k, readErr := resp.Body.Read(chunk)
					data.Write(chunk[:k])
					if readErr != nil {
						if readErr != io.EOF {
							t.Error(readErr)
						}
						break
					}
					time.Sleep(40 * time.Millisecond)
				}
				resp.Body.Close()
				if resp.StatusCode != 200 || !bytes.Equal(data.Bytes(), buf.Bytes()) {
					t.Errorf("invalid download HTTP %d", resp.StatusCode)
					return
				}
				count.Add(1)
			}
		}()
	}
	for range 4 {
		select {
		case <-ready:
		case <-time.After(15 * time.Second):
			t.Fatal("traffic startup timeout")
		}
	}
}
