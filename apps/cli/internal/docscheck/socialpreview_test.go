package docscheck

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// socialPreviewPath is the GitHub social preview image produced from the logo assets (intent 0037 S6).
const socialPreviewPath = "docs/assets/social-preview.png"

// maxSocialPreviewBytes is the 1 MB limit GitHub applies to the social preview upload.
const maxSocialPreviewBytes = 1_000_000

func TestSocialPreviewImage(t *testing.T) {
	path := filepath.Join(repoRoot, socialPreviewPath)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("social preview image missing: %v", err)
	}
	if info.Size() >= maxSocialPreviewBytes {
		t.Fatalf("%s is %d bytes, want under %d", socialPreviewPath, info.Size(), maxSocialPreviewBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", socialPreviewPath, err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("%s is not a PNG: %v", socialPreviewPath, err)
	}
	if cfg.Width != 1280 || cfg.Height != 640 {
		t.Fatalf("%s is %dx%d, want 1280x640", socialPreviewPath, cfg.Width, cfg.Height)
	}
}
