package main

import (
	"context"
	"strings"
	"testing"

	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func TestPreviewPhotoSessionEditRequiresCurrentCustomerToken(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()
	app.player = PlayerSession{
		ID:            "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CustomerToken: "current-customer-token",
		State:         "completed",
	}
	if _, err := app.PreviewPhotoSessionEdit("stale-customer-token", PhotoEditRecipeRequest{}); err == nil ||
		!strings.Contains(err.Error(), "invalid or expired") {
		t.Fatalf("PreviewPhotoSessionEdit error=%v, want invalid customer token", err)
	}
}

func TestPreviewPhotoSessionEditRejectsActiveSession(t *testing.T) {
	app := NewApp()
	app.player = PlayerSession{
		ID:    "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		State: "capturing",
	}
	app.settingsPath = "injected-settings-path"
	app.framePath = "injected-frame-path"
	app.workDir = t.TempDir()
	app.outputDir = t.TempDir()

	if _, err := app.PreviewPhotoSessionEdit(app.player.ID, PhotoEditRecipeRequest{}); err == nil ||
		!strings.Contains(err.Error(), "only available after capture and finalization") {
		t.Fatalf("PreviewPhotoSessionEdit error=%v, want active-session rejection", err)
	}
}

func TestGetPhotoSessionEditingOptionsRequiresCurrentCustomerToken(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()
	app.player = PlayerSession{
		ID:            "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CustomerToken: "current-customer-token",
		State:         string(session.Editing),
	}
	if _, err := app.GetPhotoSessionEditingOptions("stale-customer-token"); err == nil ||
		!strings.Contains(err.Error(), "invalid or expired") {
		t.Fatalf("GetPhotoSessionEditingOptions error=%v, want invalid customer token", err)
	}
}

func TestGetPhotoSessionEditingOptionsRejectsNonEditingSession(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()
	app.player = PlayerSession{
		ID:            "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		CustomerToken: "current-customer-token",
		State:         "capturing",
	}
	if _, err := app.GetPhotoSessionEditingOptions("current-customer-token"); err == nil ||
		!strings.Contains(err.Error(), "only available in the editing state") {
		t.Fatalf("GetPhotoSessionEditingOptions error=%v, want non-editing rejection", err)
	}
}
