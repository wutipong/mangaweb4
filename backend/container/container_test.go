package container

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/mangaweb4/mangaweb4-backend/ent"
	"github.com/mangaweb4/mangaweb4-backend/ent/meta"
	"github.com/mangaweb4/mangaweb4-backend/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsValidImageFile(t *testing.T) {
	cases := map[string]bool{
		"a.jpg":      true,
		"a.JPEG":     true,
		"a.Png":      true,
		"a.webp":     true,
		"a.gif":      false,
		"a.txt":      false,
		"a":          false,
		"jpg":        false,
		"dir/a.jpeg": true,
	}

	for name, expected := range cases {
		assert.Equal(t, expected, isValidImageFile(name), name)
	}
}

func TestCreateContainer(t *testing.T) {
	c, err := CreateContainer(&ent.Meta{ContainerType: meta.ContainerTypeZip})
	require.NoError(t, err)
	assert.IsType(t, &ZipContainer{}, c)

	c, err = CreateContainer(&ent.Meta{ContainerType: meta.ContainerTypeDirectory})
	require.NoError(t, err)
	assert.IsType(t, &DirectoryContainer{}, c)

	c, err = CreateContainer(&ent.Meta{ContainerType: "unknown"})
	assert.Error(t, err)
	assert.Nil(t, c)
}

func TestGuessContainerType(t *testing.T) {
	dataPath, _ := testutil.SetupDirs(t)
	img := testutil.PNG(t, 2, 2)

	testutil.WriteFile(t, filepath.Join(dataPath, "book.zip"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, "book.CBZ"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, "notes.txt"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, ".hidden.zip"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, "images", "1.png"), img)
	testutil.WriteFile(t, filepath.Join(dataPath, "only-hidden-image", ".1.png"), img)
	testutil.WriteFile(t, filepath.Join(dataPath, "only-subdir", "nested", "1.png"), img)
	testutil.WriteFile(t, filepath.Join(dataPath, "no-images", "readme.txt"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, ".hidden-dir", "1.png"), img)

	cases := []struct {
		name  string
		valid bool
		typ   meta.ContainerType
	}{
		{"book.zip", true, meta.ContainerTypeZip},
		{"book.CBZ", true, meta.ContainerTypeZip},
		{"notes.txt", false, ""},
		{".hidden.zip", false, ""},
		{"images", true, meta.ContainerTypeDirectory},
		{"only-hidden-image", false, ""},
		{"only-subdir", false, ""},
		{"no-images", false, ""},
		{".hidden-dir", false, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			info, err := os.Stat(filepath.Join(dataPath, c.name))
			require.NoError(t, err)

			typ, valid := GuessContainerType(context.Background(), c.name, info)
			assert.Equal(t, c.valid, valid)
			if c.valid {
				assert.Equal(t, c.typ, typ)
			}
		})
	}
}

func readAll(t *testing.T, r io.ReadCloser) []byte {
	t.Helper()

	data, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())

	return data
}

func TestZipContainer(t *testing.T) {
	dataPath, _ := testutil.SetupDirs(t)

	testutil.WriteZip(t, filepath.Join(dataPath, "book.zip"),
		testutil.ZipEntry{Name: "page10.jpg", Data: []byte("ten")},
		testutil.ZipEntry{Name: "page2.jpg", Data: []byte("two")},
		testutil.ZipEntry{Name: "notes.txt", Data: []byte("notes")},
		testutil.ZipEntry{Name: "page1.PNG", Data: []byte("one")},
		testutil.ZipEntry{Name: "page3.webp", Data: []byte("three")},
	)

	m := &ent.Meta{Name: "book.zip", ContainerType: meta.ContainerTypeZip}
	c, err := CreateContainer(m)
	require.NoError(t, err)

	t.Run("PopulateImageIndices sorts naturally and skips non images", func(t *testing.T) {
		require.NoError(t, c.PopulateImageIndices(context.Background()))
		assert.Equal(t, []int{3, 1, 4, 0}, m.FileIndices)
	})

	t.Run("ListItems", func(t *testing.T) {
		names, err := c.ListItems(context.Background())
		require.NoError(t, err)
		assert.Equal(t, []string{"page1.PNG", "page2.jpg", "page3.webp", "page10.jpg"}, names)
	})

	t.Run("OpenItem", func(t *testing.T) {
		reader, name, err := c.OpenItem(context.Background(), 3)
		require.NoError(t, err)
		assert.Equal(t, "page10.jpg", name)
		assert.Equal(t, []byte("ten"), readAll(t, reader))
	})

	t.Run("OpenItem out of range", func(t *testing.T) {
		_, _, err := c.OpenItem(context.Background(), len(m.FileIndices))
		assert.Error(t, err)
	})

	t.Run("OpenItem uses the base name of nested entries", func(t *testing.T) {
		testutil.WriteZip(t, filepath.Join(dataPath, "nested.zip"),
			testutil.ZipEntry{Name: "chapter/001.png", Data: []byte("x")},
		)
		nested := &ent.Meta{Name: "nested.zip", ContainerType: meta.ContainerTypeZip}
		nc, err := CreateContainer(nested)
		require.NoError(t, err)
		require.NoError(t, nc.PopulateImageIndices(context.Background()))

		_, name, err := nc.OpenItem(context.Background(), 0)
		require.NoError(t, err)
		assert.Equal(t, "001.png", name)
	})

	t.Run("OpenItem replaces names that are not valid UTF-8", func(t *testing.T) {
		testutil.WriteZip(t, filepath.Join(dataPath, "broken.zip"),
			testutil.ZipEntry{Name: "\xff\xfe.png", Data: []byte("x")},
		)
		broken := &ent.Meta{Name: "broken.zip", ContainerType: meta.ContainerTypeZip}
		bc, err := CreateContainer(broken)
		require.NoError(t, err)
		require.NoError(t, bc.PopulateImageIndices(context.Background()))

		_, name, err := bc.OpenItem(context.Background(), 0)
		require.NoError(t, err)
		assert.Equal(t, "0000.png", name)
	})

	t.Run("Download returns the archive as is", func(t *testing.T) {
		reader, filename, err := c.Download(context.Background())
		require.NoError(t, err)
		assert.Equal(t, "book.zip", filename)

		expected, err := os.ReadFile(filepath.Join(dataPath, "book.zip"))
		require.NoError(t, err)
		assert.Equal(t, expected, readAll(t, reader))
	})

	t.Run("missing archive", func(t *testing.T) {
		missing, err := CreateContainer(&ent.Meta{Name: "missing.zip", ContainerType: meta.ContainerTypeZip})
		require.NoError(t, err)

		assert.Error(t, missing.PopulateImageIndices(context.Background()))
		_, err = missing.ListItems(context.Background())
		assert.Error(t, err)
		_, _, err = missing.OpenItem(context.Background(), 0)
		assert.Error(t, err)
		_, _, err = missing.Download(context.Background())
		assert.Error(t, err)
	})
}

func TestDirectoryContainer(t *testing.T) {
	dataPath, _ := testutil.SetupDirs(t)
	dir := filepath.Join(dataPath, "album")

	testutil.WriteFile(t, filepath.Join(dir, "page10.jpg"), []byte("ten"))
	testutil.WriteFile(t, filepath.Join(dir, "page2.jpg"), []byte("two"))
	testutil.WriteFile(t, filepath.Join(dir, "notes.txt"), []byte("notes"))
	testutil.WriteFile(t, filepath.Join(dir, "page1.png"), []byte("one"))
	testutil.WriteFile(t, filepath.Join(dir, "sub", "page0.png"), []byte("zero"))

	m := &ent.Meta{Name: "album", ContainerType: meta.ContainerTypeDirectory}
	c, err := CreateContainer(m)
	require.NoError(t, err)

	require.NoError(t, c.PopulateImageIndices(context.Background()))
	assert.Len(t, m.FileIndices, 3)

	t.Run("ListItems", func(t *testing.T) {
		names, err := c.ListItems(context.Background())
		require.NoError(t, err)
		assert.Equal(t, []string{"page1.png", "page2.jpg", "page10.jpg"}, names)
	})

	t.Run("OpenItem", func(t *testing.T) {
		reader, name, err := c.OpenItem(context.Background(), 2)
		require.NoError(t, err)
		assert.Equal(t, "page10.jpg", name)
		assert.Equal(t, []byte("ten"), readAll(t, reader))
	})

	t.Run("OpenItem out of range", func(t *testing.T) {
		_, _, err := c.OpenItem(context.Background(), 3)
		assert.Error(t, err)
	})

	t.Run("Download packs the images into an archive in page order", func(t *testing.T) {
		reader, filename, err := c.Download(context.Background())
		require.NoError(t, err)
		assert.Equal(t, "album.zip", filename)

		data := readAll(t, reader)
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		require.NoError(t, err)

		var names []string
		contents := map[string]string{}
		for _, f := range zr.File {
			names = append(names, f.Name)
			rc, err := f.Open()
			require.NoError(t, err)
			contents[f.Name] = string(readAll(t, rc))
		}

		assert.Equal(t, []string{"page1.png", "page2.jpg", "page10.jpg"}, names)
		assert.Equal(t, map[string]string{"page1.png": "one", "page2.jpg": "two", "page10.jpg": "ten"}, contents)
	})

	t.Run("missing directory", func(t *testing.T) {
		missing, err := CreateContainer(&ent.Meta{Name: "missing", ContainerType: meta.ContainerTypeDirectory})
		require.NoError(t, err)

		assert.Error(t, missing.PopulateImageIndices(context.Background()))
		_, err = missing.ListItems(context.Background())
		assert.Error(t, err)
	})
}
