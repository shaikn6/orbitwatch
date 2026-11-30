package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A negative -top used to slice flybys[:-1] and panic, even with no close
// approaches at all. It must be rejected with an error instead.
func TestScreenOnceRejectsNegativeTop(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gp_x.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := screenOnce(screenConfig{
		elements: filepath.Join(dir, "gp_*.json"), start: time.Now().UTC(), hours: 1,
		maxAge: time.Hour, top: -1, out: filepath.Join(dir, "out"),
	})
	if err == nil {
		t.Fatal("expected an error for negative top, got nil")
	}
}
