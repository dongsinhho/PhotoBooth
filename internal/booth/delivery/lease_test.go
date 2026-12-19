//go:build windows || linux

package delivery

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestLANLeaseAcrossProcessExit(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestLANLeaseChild$", "-test.v")
	cmd.Env = append(os.Environ(), "PHOTOBOOTH_LEASE_TEST_CHILD=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if scanner.Text() == "LEASE_READY" {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("lease child failed")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("lease child timed out")
	}
	if lease, err := acquireLANLease(); err == nil {
		_ = lease.Close()
		t.Fatal("another process acquired the held lease")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatalf("lease unavailable after process death: %v", err)
	}
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLANLeaseChild(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_LEASE_TEST_CHILD") != "1" {
		t.Skip("child only")
	}
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	fmt.Println("LEASE_READY")
	for {
		time.Sleep(time.Hour)
	}
}
