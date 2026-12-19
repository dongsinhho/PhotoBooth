package main

import (
	"bytes"
	"fmt"
	"image/color"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

// Hold the first JPEG write to model a slow client without relying on TCP buffer sizes.
type delayedPhotoWriter struct {
	http.ResponseWriter
	ready  chan<- struct{}
	resume <-chan struct{}
}

func (w *delayedPhotoWriter) Write(p []byte) (int, error) {
	if w.ready != nil && w.Header().Get("Content-Type") == "image/jpeg" {
		w.ready <- struct{}{}
		w.ready = nil
		<-w.resume
	}
	return w.ResponseWriter.Write(p)
}

func TestDemoLocalSaveDuringConcurrentDownloads(t *testing.T) {
	app := newDemoLocalSaveApp(t)
	store, err := delivery.OpenGrantStore(filepath.Join(t.TempDir(), "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := delivery.NewHTTPHandler(store, func(id, artifact string) (string, error) {
		return resolveGuestPhoto(app.workDir, app.outputDir, id, artifact)
	})
	if err != nil {
		t.Fatal(err)
	}
	_, network, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.SetAllowedClientNetwork(network); err != nil {
		t.Fatal(err)
	}
	ready := make(chan struct{}, 4)
	resume := make(chan struct{})
	release := sync.OnceFunc(func() { close(resume) })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "192.168.1.24:43210"
		handler.ServeHTTP(&delayedPhotoWriter{w, ready, resume}, r)
	}))
	defer server.Close()
	defer release()
	client := server.Client()
	client.Timeout = 60 * time.Second
	get := func(link string, want int, photo []byte) error {
		resp, err := client.Get(link)
		if err != nil {
			return fmt.Errorf("download failed")
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want || (want == 200 && !bytes.Equal(data, photo)) {
			return fmt.Errorf("unexpected HTTP %d or incorrect photo, expected HTTP %d", resp.StatusCode, want)
		}
		return nil
	}
	done := make(chan error, 4)
	var link string
	var photo []byte
	for i := 1; i <= 4; i++ {
		id := fmt.Sprintf("%032x", i)
		_, m := seedInterruptedWailsSession(t, app, id, session.PhaseOutputFinalized, app.playerShotCount, true)
		photo = writeLANFixture(t, m.OutputPath, color.RGBA{R: uint8(i * 50), A: 255})
		_, token, err := store.Create(id, "final-photo", m.OutputPath, delivery.DefaultGrantTTL, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		link = server.URL + "/d/" + token
		go func(url string, data []byte) { done <- get(url, 200, data) }(link, photo)
	}
	deadline := time.After(10 * time.Second)
	for range 4 {
		select {
		case <-ready:
		case err := <-done:
			t.Fatalf("download ended prematurely: %v", err)
		case <-deadline:
			t.Fatal("four downloads did not reach JPEG streaming")
		}
	}
	if err := get(link, 503, nil); err != nil {
		t.Fatal(err)
	}
	runDemoLocalSave(t, app)
	release()
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := get(link, 200, photo); err != nil {
		t.Fatal(err)
	}
}
