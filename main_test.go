package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func size(t *testing.T, path string) image.Point {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return image.Pt(c.Width, c.Height)
}

func writePNG(t *testing.T, path string, w, h int) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
}

func TestUpscale(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		w, h int
		want image.Point
	}{
		{1240, 1754, image.Pt(2480, 3508)}, // A4 at 150 dpi -> 300 dpi
		{700, 160, image.Pt(2800, 640)},    // tiny: capped at 4x
		{4000, 3000, image.Pt(4000, 3000)}, // already big: untouched
	}
	for _, c := range cases {
		p := filepath.Join(dir, "x.jpg") // extension lies on purpose
		writePNG(t, p, c.w, c.h)
		if err := upscale(p); err != nil {
			t.Fatal(err)
		}
		if got := size(t, p); got != c.want {
			t.Errorf("%dx%d: got %v, want %v", c.w, c.h, got, c.want)
		}
	}

	pdf := filepath.Join(dir, "doc.pdf")
	os.WriteFile(pdf, []byte("%PDF-1.4 not an image"), 0o644)
	if err := upscale(pdf); err != nil {
		t.Fatalf("pdf should pass through untouched: %v", err)
	}
	if b, _ := os.ReadFile(pdf); string(b) != "%PDF-1.4 not an image" {
		t.Error("pdf was modified")
	}
}

func TestLoadEnv(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(p, []byte("# comment\nPORT = \"8080\"\r\nKEEP=fromfile\n"), 0o644)
	t.Setenv("KEEP", "real")
	t.Setenv("PORT", "")
	os.Unsetenv("PORT")
	loadEnv(p)
	if got := os.Getenv("PORT"); got != "8080" {
		t.Errorf("PORT = %q, want 8080", got)
	}
	if got := os.Getenv("KEEP"); got != "real" {
		t.Errorf("real env should win, got %q", got)
	}
}
