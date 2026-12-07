// Package testutil provides filesystem and configuration helpers for tests.
package testutil

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/mangaweb4/mangaweb4-backend/configuration"
)

// SetConfig applies the configuration for the duration of the test.
func SetConfig(t testing.TB, c configuration.Config) {
	t.Helper()

	previous := configuration.Get()
	configuration.Init(c)
	t.Cleanup(func() { configuration.Init(previous) })
}

// SetupDirs creates temporary data and cache directories and configures them.
func SetupDirs(t testing.TB) (dataPath, cachePath string) {
	t.Helper()

	dataPath = t.TempDir()
	cachePath = t.TempDir()
	SetConfig(t, configuration.Config{DataPath: dataPath, CachePath: cachePath})

	return
}

// WriteFile creates a file, and its parent directories, with the given content.
func WriteFile(t testing.TB, path string, content []byte) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

// ZipEntry is a single file inside an archive created by WriteZip.
type ZipEntry struct {
	Name string
	Data []byte
}

// WriteZip creates a zip archive whose entries keep the given order.
func WriteZip(t testing.TB, path string, entries ...ZipEntry) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	w := zip.NewWriter(f)
	for _, e := range entries {
		fw, err := w.Create(e.Name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = fw.Write(e.Data); err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

// PNG returns the bytes of a solid colour PNG image.
func PNG(t testing.TB, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}
