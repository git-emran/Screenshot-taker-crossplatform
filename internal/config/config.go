package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Settings struct {
	DefaultSaveDir  string `json:"defaultSaveDir"`
	LastColor       string `json:"lastColor"`
	LastStrokeWidth int    `json:"lastStrokeWidth"`
}

func defaults() Settings {
	home, _ := os.UserHomeDir()
	return Settings{
		DefaultSaveDir:  filepath.Join(home, "Picutres", "Screenshots"),
		LastColor:       "#ff3b30",
		LastStrokeWidth: 4,
	}
}

func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(dir, "screenshot-annotator")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", err
	}

	return filepath.Join(appDir, "settings.json"), nil
}

func Load() Settings {
	p, err := path()
	if err != nil {
		return defaults()
	}

	data, err := os.ReadFile(p)
	if err != nil {
		return defaults()
	}

	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return defaults()
	}
	return s
}

func Save(s Settings) error {
	p, err := path()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(p, data, 0644)
}
