package meta

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mangaweb4/mangaweb4-backend/configuration"
	"github.com/mangaweb4/mangaweb4-backend/ent"
	"github.com/mangaweb4/mangaweb4-backend/ent/meta"
	"github.com/mangaweb4/mangaweb4-backend/grpc"
	"github.com/mangaweb4/mangaweb4-backend/internal/testdb"
	"github.com/mangaweb4/mangaweb4-backend/internal/testutil"
	"github.com/mangaweb4/mangaweb4-backend/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T) *ent.Client {
	t.Helper()

	db, client, err := testdb.New(t)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	return client
}

func tagNames(tags []*ent.Tag) []string {
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = t.Name
	}

	return out
}

func TestListDir(t *testing.T) {
	dataPath, _ := testutil.SetupDirs(t)
	img := testutil.PNG(t, 2, 2)

	testutil.WriteZip(t, filepath.Join(dataPath, "a.zip"))
	testutil.WriteZip(t, filepath.Join(dataPath, ".hidden.zip"))
	testutil.WriteFile(t, filepath.Join(dataPath, "readme.txt"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, "album", "1.png"), img)
	testutil.WriteZip(t, filepath.Join(dataPath, "group", "b.cbz"))
	testutil.WriteFile(t, filepath.Join(dataPath, "group", "deep", "c.zip"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, ".git", "d.zip"), nil)
	testutil.WriteFile(t, filepath.Join(dataPath, "empty", "notes.txt"), nil)

	files, err := ListDir("")
	require.NoError(t, err)

	got := map[string]meta.ContainerType{}
	for _, f := range files {
		got[f.Name] = f.Type
	}

	assert.Equal(t, map[string]meta.ContainerType{
		"a.zip":                                 meta.ContainerTypeZip,
		"album":                                 meta.ContainerTypeDirectory,
		filepath.Join("group", "b.cbz"):         meta.ContainerTypeZip,
		filepath.Join("group", "deep", "c.zip"): meta.ContainerTypeZip,
	}, got)
	assert.Len(t, files, len(got), "no duplicated entries")
}

func TestListDirMissing(t *testing.T) {
	testutil.SetupDirs(t)

	_, err := ListDir("missing")
	assert.Error(t, err)
}

func TestWriteRead(t *testing.T) {
	ctx := context.Background()
	client := newTestClient(t)

	assert.False(t, IsItemExist(ctx, client, "a.zip"))
	_, err := Read(ctx, client, "a.zip")
	assert.Error(t, err)

	created := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	require.NoError(t, Write(ctx, client, &ent.Meta{
		Name:          "a.zip",
		CreateTime:    created,
		FileIndices:   []int{2, 0, 1},
		Active:        true,
		ContainerType: meta.ContainerTypeDirectory,
	}))
	assert.True(t, IsItemExist(ctx, client, "a.zip"))

	got, err := Read(ctx, client, "a.zip")
	require.NoError(t, err)
	assert.Equal(t, []int{2, 0, 1}, got.FileIndices)
	assert.Equal(t, meta.ContainerTypeDirectory, got.ContainerType)
	assert.True(t, got.CreateTime.Equal(created))

	// Writing an existing name updates the row, including the thumbnail settings.
	got.Active = false
	got.FileIndices = []int{5}
	got.ThumbnailIndex = 3
	got.ThumbnailX, got.ThumbnailY, got.ThumbnailWidth, got.ThumbnailHeight = 1, 2, 3, 4
	require.NoError(t, Write(ctx, client, got))

	updated, err := Read(ctx, client, "a.zip")
	require.NoError(t, err)
	assert.Equal(t, got.ID, updated.ID)
	assert.False(t, updated.Active)
	assert.Equal(t, []int{5}, updated.FileIndices)
	assert.Equal(t, 3, updated.ThumbnailIndex)
	assert.Equal(t, []int{1, 2, 3, 4},
		[]int{updated.ThumbnailX, updated.ThumbnailY, updated.ThumbnailWidth, updated.ThumbnailHeight})

	count, err := client.Meta.Query().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestReadAllOnlyActive(t *testing.T) {
	ctx := context.Background()
	client := newTestClient(t)

	client.Meta.Create().SetName("active").SaveX(ctx)
	client.Meta.Create().SetName("inactive").SetActive(false).SaveX(ctx)

	items, err := ReadAll(ctx, client)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "active", items[0].Name)
}

func TestCreateQueryFilters(t *testing.T) {
	ctx := context.Background()
	client := newTestClient(t)

	u, err := user.GetUser(ctx, client, "")
	require.NoError(t, err)

	favTag := client.Tag.Create().SetName("fav").SaveX(ctx)
	u.Update().AddFavoriteTags(favTag).ExecX(ctx)

	client.Meta.Create().SetName("visible").AddTags(favTag).SaveX(ctx)
	client.Meta.Create().SetName("plain").SaveX(ctx)
	client.Meta.Create().SetName("inactive").SetActive(false).SaveX(ctx)
	client.Meta.Create().SetName("hidden").SetHidden(true).SaveX(ctx)

	read := func(q QueryParams) []string {
		items, err := ReadPage(ctx, client, u, q)
		require.NoError(t, err)

		out := make([]string, len(items))
		for i, m := range items {
			out[i] = m.Name
		}

		return out
	}

	asc := grpc.SortOrder_SORT_ORDER_ASCENDING

	assert.Equal(t, []string{"plain", "visible"},
		read(QueryParams{SortBy: grpc.SortField_SORT_FIELD_NAME, SortOrder: asc}))
	assert.Equal(t, []string{"visible"},
		read(QueryParams{Filter: grpc.Filter_FILTER_FAVORITE_TAGS, SortBy: grpc.SortField_SORT_FIELD_NAME, SortOrder: asc}))
	assert.Equal(t, []string{"visible"},
		read(QueryParams{SearchTag: "fav", SortBy: grpc.SortField_SORT_FIELD_NAME, SortOrder: asc}))

	count, err := Count(ctx, client, u, QueryParams{SortBy: grpc.SortField_SORT_FIELD_NAME})
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	t.Run("unknown tag", func(t *testing.T) {
		_, err := ReadPage(ctx, client, u, QueryParams{SearchTag: "missing", SortBy: grpc.SortField_SORT_FIELD_NAME})
		assert.Error(t, err)

		_, err = Count(ctx, client, u, QueryParams{SearchTag: "missing", SortBy: grpc.SortField_SORT_FIELD_NAME})
		assert.Error(t, err)
	})

	t.Run("unsupported sort field", func(t *testing.T) {
		_, err := ReadPage(ctx, client, u, QueryParams{SortBy: grpc.SortField_SORT_FIELD_ITEMCOUNT})
		assert.Error(t, err)
	})
}

func TestNewItem(t *testing.T) {
	ctx := context.Background()
	dataPath, _ := testutil.SetupDirs(t)
	client := newTestClient(t)

	zipPath := filepath.Join(dataPath, "book.zip")
	testutil.WriteZip(t, zipPath,
		testutil.ZipEntry{Name: "p10.png", Data: []byte("1")},
		testutil.ZipEntry{Name: "p2.png", Data: []byte("2")},
		testutil.ZipEntry{Name: "info.txt", Data: []byte("3")},
	)
	modTime := time.Date(2020, 2, 3, 4, 5, 6, 0, time.UTC)
	require.NoError(t, os.Chtimes(zipPath, modTime, modTime))

	t.Run("zip", func(t *testing.T) {
		item, err := NewItem(ctx, client, "book.zip", meta.ContainerTypeZip)
		require.NoError(t, err)

		assert.Equal(t, []int{1, 0}, item.FileIndices)
		assert.True(t, item.CreateTime.Equal(modTime), "create time comes from the file modification time")
		assert.True(t, IsItemExist(ctx, client, "book.zip"))
	})

	t.Run("directory", func(t *testing.T) {
		testutil.WriteFile(t, filepath.Join(dataPath, "album", "2.png"), nil)
		testutil.WriteFile(t, filepath.Join(dataPath, "album", "1.png"), nil)

		item, err := NewItem(ctx, client, "album", meta.ContainerTypeDirectory)
		require.NoError(t, err)
		assert.Equal(t, meta.ContainerTypeDirectory, item.ContainerType)
		assert.Len(t, item.FileIndices, 2)
	})

	t.Run("missing file is not stored", func(t *testing.T) {
		_, err := NewItem(ctx, client, "missing.zip", meta.ContainerTypeZip)
		assert.Error(t, err)
		assert.False(t, IsItemExist(ctx, client, "missing.zip"))
	})
}

func TestPopulateTags(t *testing.T) {
	ctx := context.Background()
	client := newTestClient(t)
	testutil.SetConfig(t, configuration.Config{})

	createTime := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	m := client.Meta.Create().SetName("[Author][Genre] Title [Author].zip").SetCreateTime(createTime).SaveX(ctx)

	t.Run("creates missing tags and sets their last update", func(t *testing.T) {
		out, tags, err := PopulateTags(ctx, client, m)
		require.NoError(t, err)

		assert.ElementsMatch(t, []string{"Author", "Genre"}, tagNames(tags))
		attached := out.QueryTags().AllX(ctx)
		assert.ElementsMatch(t, []string{"Author", "Genre"}, tagNames(attached))

		for _, tg := range attached {
			assert.True(t, tg.LastUpdate.Equal(createTime), tg.Name)
		}
	})

	t.Run("running it again does not duplicate tags", func(t *testing.T) {
		_, tags, err := PopulateTags(ctx, client, m)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"Author", "Genre"}, tagNames(tags))
		assert.Equal(t, 2, client.Tag.Query().CountX(ctx))
	})

	t.Run("reuses existing tags and only moves last update forward", func(t *testing.T) {
		newer := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		client.Tag.Create().SetName("Shared").SetLastUpdate(newer).SaveX(ctx)

		older := client.Meta.Create().
			SetName("[Shared] Other.zip").
			SetCreateTime(createTime.Add(-time.Hour)).
			SaveX(ctx)

		_, _, err := PopulateTags(ctx, client, older)
		require.NoError(t, err)

		shared, err := client.Tag.Query().All(ctx)
		require.NoError(t, err)
		for _, tg := range shared {
			if tg.Name == "Shared" {
				assert.True(t, tg.LastUpdate.Equal(newer), "last update must not move backwards")
			}
		}
		assert.Equal(t, 3, len(shared))
	})

	t.Run("no tags in the name", func(t *testing.T) {
		plain := client.Meta.Create().SetName("plain.zip").SaveX(ctx)

		_, tags, err := PopulateTags(ctx, client, plain)
		require.NoError(t, err)
		assert.Empty(t, tags)
	})
}

func TestPopulateTagsFirstLevelDirectory(t *testing.T) {
	ctx := context.Background()
	client := newTestClient(t)
	testutil.SetConfig(t, configuration.Config{FirstLevelDirAsTag: true})

	m := client.Meta.Create().SetName(filepath.Join("Series", "[Author] Title.zip")).SaveX(ctx)

	_, tags, err := PopulateTags(ctx, client, m)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Series", "Author"}, tagNames(tags))
}

func TestThumbnailPath(t *testing.T) {
	_, cachePath := testutil.SetupDirs(t)

	assert.Equal(t, filepath.Join(cachePath, "meta", "42.jpg"), CreateThumbnailPath(42))
}

func TestDeleteThumbnail(t *testing.T) {
	testutil.SetupDirs(t)
	m := &ent.Meta{ID: 7}

	assert.NoError(t, DeleteThumbnail(m), "deleting a missing thumbnail is not an error")

	testutil.WriteFile(t, CreateThumbnailPath(m.ID), []byte("x"))
	require.NoError(t, DeleteThumbnail(m))
	assert.NoFileExists(t, CreateThumbnailPath(m.ID))
}

func TestGetThumbnailBytes(t *testing.T) {
	dataPath, _ := testutil.SetupDirs(t)

	testutil.WriteZip(t, filepath.Join(dataPath, "book.zip"),
		testutil.ZipEntry{Name: "tall.png", Data: testutil.PNG(t, 100, 1020)},
		testutil.ZipEntry{Name: "small.png", Data: testutil.PNG(t, 40, 30)},
	)

	newMeta := func(id int, thumbIndex int) *ent.Meta {
		return &ent.Meta{
			ID:             id,
			Name:           "book.zip",
			ContainerType:  meta.ContainerTypeZip,
			FileIndices:    []int{0, 1},
			ThumbnailIndex: thumbIndex,
		}
	}

	t.Run("large images are scaled down to the thumbnail height and cached", func(t *testing.T) {
		m := newMeta(1, 0)

		data, err := GetThumbnailBytes(m)
		require.NoError(t, err)
		require.NotEmpty(t, data)
		assert.Equal(t, []byte{0xff, 0xd8}, data[:2], "jpeg signature")
		assert.FileExists(t, CreateThumbnailPath(m.ID))

		img, err := CreateThumbnail(m)
		require.NoError(t, err)
		defer img.Close()
		assert.Equal(t, THUMBNAIL_HEIGHT, img.Height())
		assert.Equal(t, 50, img.Width())

		// The cached file is served even when the source is gone.
		require.NoError(t, os.Remove(filepath.Join(dataPath, "book.zip")))
		cached, err := GetThumbnailBytes(m)
		require.NoError(t, err)
		assert.NotEmpty(t, cached)
	})

	t.Run("small images keep their size", func(t *testing.T) {
		testutil.WriteZip(t, filepath.Join(dataPath, "book.zip"),
			testutil.ZipEntry{Name: "tall.png", Data: testutil.PNG(t, 100, 1020)},
			testutil.ZipEntry{Name: "small.png", Data: testutil.PNG(t, 40, 30)},
		)

		img, err := CreateThumbnail(newMeta(2, 1))
		require.NoError(t, err)
		defer img.Close()
		assert.Equal(t, 40, img.Width())
		assert.Equal(t, 30, img.Height())
	})

	t.Run("crop area is applied before scaling", func(t *testing.T) {
		m := newMeta(3, 1)
		m.ThumbnailX, m.ThumbnailY, m.ThumbnailWidth, m.ThumbnailHeight = 10, 5, 20, 10

		img, err := CreateThumbnail(m)
		require.NoError(t, err)
		defer img.Close()
		assert.Equal(t, 20, img.Width())
		assert.Equal(t, 10, img.Height())
	})

	t.Run("crop area outside the image fails", func(t *testing.T) {
		m := newMeta(4, 1)
		m.ThumbnailX, m.ThumbnailY, m.ThumbnailWidth, m.ThumbnailHeight = 30, 20, 100, 100

		_, err := CreateThumbnail(m)
		assert.Error(t, err)
	})

	t.Run("invalid thumbnail index", func(t *testing.T) {
		_, err := CreateThumbnail(newMeta(5, 9))
		assert.Error(t, err)
	})

	t.Run("invalid container type", func(t *testing.T) {
		_, err := CreateThumbnail(&ent.Meta{ContainerType: "unknown"})
		assert.Error(t, err)
	})
}
