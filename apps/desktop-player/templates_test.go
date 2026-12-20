package main

import (
	"testing"
)

func TestBundledFrameTemplatesInstallAndValidate(t *testing.T) {
	framesDir := t.TempDir()
	if err := installFrameTemplates(framesDir); err != nil {
		t.Fatal(err)
	}
	items := listFrameTemplates(framesDir)
	if len(items) != 3 {
		t.Fatalf("template count=%d, want 3: %+v", len(items), items)
	}
	want := map[int]bool{3: false, 4: false, 5: false}
	for _, item := range items {
		if _, ok := want[item.SlotCount]; !ok {
			t.Fatalf("unexpected template slot count: %+v", item)
		}
		want[item.SlotCount] = true
	}
	for slots, found := range want {
		if !found {
			t.Errorf("missing %d-slot template", slots)
		}
	}
}
