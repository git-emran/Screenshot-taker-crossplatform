package export

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func SavePng(base64Data string, dir string) (string, error) {
	base64Data = strings.TrimPrefix(base64Data, "data:image/png;base64,")
	bytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return "", fmt.Errorf("invalid image Data: %w", err)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("couldnt create save folder: %w", err)
	}

	fileName := fmt.Sprintf("screenshot-%s.png", time.Now().Format("2006-01-02-150405"))
	path := filepath.Join(dir, fileName)

	if err := os.WriteFile(path, bytes, 0o644); err != nil {
		return "", fmt.Errorf("couldnt write file %w", err)
	}

	return path, nil
}
