package config

import "testing"

func TestLoad_DefaultsWhenNoFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	s := Load()

	if s.DefaultSaveDir == "" {
		t.Error("expected a non-empty default save directory")
	}

	if s.LastStrokeWidth != 4 {
		t.Errorf("expected default stroke width 4, got %d", s.LastStrokeWidth)
	}
}

func TestSaveThenLoad_RoundTrips(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	want := Settings{DefaultSaveDir: "/tmp/whatever", LastColor: "#00ff00", LastStrokeWidth: 9}

	if err := Save(want); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	got := Load()
	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}
