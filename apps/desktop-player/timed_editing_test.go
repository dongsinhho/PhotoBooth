package main

import (
	"testing"

	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func TestValidEditingCaptureSetAllowsOnlyFinalizedTimedPartialSet(t *testing.T) {
	manifest := &session.Manifest{
		PhotoSession: &session.PhotoSessionRuntimeSnapshot{
			Status: session.PhotoSessionFinalized, SuccessfulStillPhotos: 2,
		},
	}
	item := session.RecoveryItem{
		ExpectedShots: 3, CompletedShots: 2,
		CapturePaths: []string{"capture-01.jpg", "capture-02.jpg"},
		Manifest:     manifest,
	}
	if !validEditingCaptureSet(item) {
		t.Fatal("finalized timed session with two committed captures should be editable")
	}
	manifest.PhotoSession.Status = session.PhotoSessionFinalizing
	if validEditingCaptureSet(item) {
		t.Fatal("non-finalized timed session must not enter editing")
	}
	manifest.PhotoSession.Status = session.PhotoSessionFinalized
	manifest.PhotoSession.SuccessfulStillPhotos = 1
	if validEditingCaptureSet(item) {
		t.Fatal("runtime successful count mismatch must not enter editing")
	}
}
