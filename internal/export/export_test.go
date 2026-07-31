package export

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavePng(t *testing.T) {
	dir := t.TempDir()
	encoded := base64.StdEncoding.EncodeToString([]byte("fake png bytes"))

	path, err := SavePng(encoded, dir)
	if err != nil {
		t.Errorf("save png returned error %v", err)
	}

	if !strings.HasPrefix(filepath.Base(path), "screenshot-") {
		t.Errorf("filename %q doesnt have expected prefix", filepath.Base(path))
	}

	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected file to exist at %s: %v", path, err)
	}
}

func TestSavePng_StripsDataURLPrefix(t *testing.T) {
	dir := os.TempDir()
	encoded := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("fake"))

	if _, err := SavePng(encoded, dir); err != nil {
		t.Fatalf("expected data URL to be stripped cleanly, got error %v", err)
	}
}

func TestSavePng_InvalidBase64(t *testing.T) {
	dir := t.TempDir()

	if _, err := SavePng("not-valid-base64", dir); err == nil {
		t.Error("expected an error for invalid base64 data, got nil")
	}
}
