package main

import (
	"bytes"
	"crypto/subtle"
	_ "embed"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

//go:embed web/index.html
var page string

//go:embed web/hero.jpg
var hero []byte

//go:embed web/logo.png
var logo []byte

var formats = map[string]bool{"md": true, "text": true, "json": true}

const (
	dpi        = 300
	a4LongSide = 3508 // px of A4's long side at 300 dpi
	maxScale   = 4    // don't blow tiny snippets up past 4x
)

// upscale enlarges an image so its long side reaches A4 at 300 dpi.
// Unknown formats and images already big enough are left alone (scale 1).
// Returns the scale applied so OCR box coordinates can be mapped back to the original.
func upscale(path string) (float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 1, err
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return 1, nil // not a format Go can decode; let AksonOCR try it as-is
	}
	b := src.Bounds()
	long := max(b.Dx(), b.Dy())
	scale := min(float64(a4LongSide)/float64(long), maxScale)
	if scale <= 1 {
		return 1, nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)

	out, err := os.Create(path)
	if err != nil {
		return 1, err
	}
	defer out.Close()
	return scale, png.Encode(out, dst) // PNG content under any extension: AksonOCR sniffs the bytes
}

// ponytail: one OCR at a time (each run loads ~1.3 GB of models); keep a persistent Python worker if throughput matters.
var ocrMu sync.Mutex

func aksonocr(path, format string) ([]byte, error) {
	bin := os.Getenv("AKSONOCR_PATH")
	if bin == "" {
		bin = "aksonocr"
	}
	var out, stderr bytes.Buffer
	cmd := exec.Command(bin, path, "-f", format, "-q", "--dpi", strconv.Itoa(dpi))
	cmd.Env = append(os.Environ(), "PYTHONUTF8=1", "HF_HUB_DISABLE_SYMLINKS_WARNING=1")
	cmd.Stdout, cmd.Stderr = &out, &stderr

	ocrMu.Lock()
	err := cmd.Run()
	ocrMu.Unlock()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:] // last line = the Python exception
		}
		return nil, fiber.NewError(fiber.StatusInternalServerError, "ocr failed: "+msg+" ("+err.Error()+")")
	}
	return out.Bytes(), nil
}

// loadEnv sets KEY=VALUE lines from path; variables already set in the real environment win.
func loadEnv(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return // no .env is fine
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
}

// requireKey rejects requests without "Authorization: Bearer $API_KEY". No API_KEY = open (local dev only).
func requireKey(c *fiber.Ctx) error {
	key := os.Getenv("API_KEY")
	got, ok := strings.CutPrefix(c.Get("Authorization"), "Bearer ")
	if key != "" && (!ok || subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1) {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid or missing API key")
	}
	return c.Next()
}

func main() {
	loadEnv(".env")
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	if os.Getenv("API_KEY") == "" {
		log.Println("WARNING: API_KEY not set, POST /ocr is open to anyone")
	}

	app := fiber.New(fiber.Config{BodyLimit: 50 << 20}) // 50 MB

	app.Get("/", func(c *fiber.Ctx) error {
		c.Type("html", "utf-8")
		return c.SendString(page)
	})
	app.Get("/hero.jpg", func(c *fiber.Ctx) error {
		c.Type("jpg")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Send(hero)
	})
	app.Get("/logo.png", func(c *fiber.Ctx) error {
		c.Type("png")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Send(logo)
	})

	// POST /ocr  multipart: image=<image or pdf>, format=md|text|json (default md)
	app.Post("/ocr", requireKey, func(c *fiber.Ctx) error {
		file, err := c.FormFile("image")
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "missing form file 'image'")
		}
		format := c.FormValue("format", "md")
		if !formats[format] {
			return fiber.NewError(fiber.StatusBadRequest, "invalid format (md|text|json)")
		}

		dir, err := os.MkdirTemp("", "ocr")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "input"+filepath.Ext(file.Filename))
		if err := c.SaveFile(file, path); err != nil {
			return err
		}

		scale, err := upscale(path)
		if err != nil {
			return err
		}
		c.Set("X-OCR-Scale", strconv.FormatFloat(scale, 'f', -1, 64)) // original px = box px / scale
		out, err := aksonocr(path, format)
		if err != nil {
			return err
		}
		if format == "json" {
			c.Type("json", "utf-8")
			return c.Send(out) // AksonOCR's own JSON: pages, blocks, lines, boxes
		}
		return c.JSON(fiber.Map{"text": strings.TrimSpace(string(out)), "format": format})
	})

	log.Fatal(app.Listen(":" + port))
}
