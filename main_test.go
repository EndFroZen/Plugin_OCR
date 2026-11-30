package main

import (
	"image"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRequireKey(t *testing.T) {
	app := fiber.New()
	app.Post("/", requireKey, func(c *fiber.Ctx) error { return c.SendString("ok") })
	status := func(auth string) int {
		req := httptest.NewRequest("POST", "/", nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode
	}
	t.Setenv("API_KEY", "s3cret")
	for auth, want := range map[string]int{"": 401, "Bearer wrong": 401, "s3cret": 401, "Bearer s3cret": 200} {
		if got := status(auth); got != want {
			t.Errorf("%q: got %d, want %d", auth, got, want)
		}
	}
	t.Setenv("API_KEY", "")
	if got := status(""); got != 200 {
		t.Errorf("no API_KEY should be open, got %d", got)
	}
}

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
		w, h  int
		want  image.Point
		scale float64
	}{
		{1240, 1754, image.Pt(2480, 3508), 2}, // A4 at 150 dpi -> 300 dpi
		{700, 160, image.Pt(2800, 640), 4},    // tiny: capped at 4x
		{4000, 3000, image.Pt(4000, 3000), 1}, // already big: untouched
	}
	for _, c := range cases {
		p := filepath.Join(dir, "x.jpg") // extension lies on purpose
		writePNG(t, p, c.w, c.h)
		scale, err := upscale(p)
		if err != nil {
			t.Fatal(err)
		}
		if scale != c.scale {
			t.Errorf("%dx%d: scale %v, want %v", c.w, c.h, scale, c.scale)
		}
		if got := size(t, p); got != c.want {
			t.Errorf("%dx%d: got %v, want %v", c.w, c.h, got, c.want)
		}
	}

	pdf := filepath.Join(dir, "doc.pdf")
	os.WriteFile(pdf, []byte("%PDF-1.4 not an image"), 0o644)
	if scale, err := upscale(pdf); err != nil || scale != 1 {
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
