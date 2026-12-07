package maintenance

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mangaweb4/mangaweb4-backend/configuration"
	"github.com/mangaweb4/mangaweb4-backend/ent/meta"
	"github.com/mangaweb4/mangaweb4-backend/internal/testdb"
	"github.com/mangaweb4/mangaweb4-backend/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanLibrary(t *testing.T) {
	ctx := context.Background()
	dataPath, _ := testutil.SetupDirs(t)

	db, client, err := testdb.New(t)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	image := testutil.ZipEntry{Name: "1.png", Data: testutil.PNG(t, 2, 2)}
	testutil.WriteZip(t, filepath.Join(dataPath, "[Author] New.zip"), image)
	testutil.WriteZip(t, filepath.Join(dataPath, "existing.zip"), image)
	testutil.WriteZip(t, filepath.Join(dataPath, "returned.zip"), image)
	testutil.WriteFile(t, filepath.Join(dataPath, "album", "1.png"), image.Data)

	client.Meta.Create().SetName("existing.zip").SetFileIndices([]int{0}).SaveX(ctx)
	client.Meta.Create().SetName("returned.zip").SetFileIndices([]int{0}).SetActive(false).SaveX(ctx)
	client.Meta.Create().SetName("removed.zip").SetFileIndices([]int{0}).SaveX(ctx)

	require.NoError(t, ScanLibrary(ctx, client))

	active := func(name string) bool {
		return client.Meta.Query().Where(meta.Name(name), meta.Active(true)).ExistX(ctx)
	}

	t.Run("new files get metadata and tags", func(t *testing.T) {
		m := client.Meta.Query().Where(meta.Name("[Author] New.zip")).OnlyX(ctx)
		assert.True(t, m.Active)
		assert.Equal(t, meta.ContainerTypeZip, m.ContainerType)
		assert.Equal(t, []int{0}, m.FileIndices)

		tags := m.QueryTags().AllX(ctx)
		require.Len(t, tags, 1)
		assert.Equal(t, "Author", tags[0].Name)
	})

	t.Run("new directories are detected", func(t *testing.T) {
		m := client.Meta.Query().Where(meta.Name("album")).OnlyX(ctx)
		assert.Equal(t, meta.ContainerTypeDirectory, m.ContainerType)
	})

	t.Run("existing metadata is kept", func(t *testing.T) {
		assert.True(t, active("existing.zip"))
		assert.Equal(t, 1, client.Meta.Query().Where(meta.Name("existing.zip")).CountX(ctx))
	})

	t.Run("inactive metadata is reactivated when the file returns", func(t *testing.T) {
		assert.True(t, active("returned.zip"))
		assert.Equal(t, 1, client.Meta.Query().Where(meta.Name("returned.zip")).CountX(ctx))
	})

	t.Run("metadata of missing files is inactivated, not deleted", func(t *testing.T) {
		assert.False(t, active("removed.zip"))
		assert.Equal(t, 1, client.Meta.Query().Where(meta.Name("removed.zip")).CountX(ctx))
	})

	t.Run("scanning again is idempotent", func(t *testing.T) {
		before := client.Meta.Query().CountX(ctx)
		require.NoError(t, ScanLibrary(ctx, client))
		assert.Equal(t, before, client.Meta.Query().CountX(ctx))
		assert.Equal(t, 1, client.Tag.Query().CountX(ctx))
	})
}

func TestScanLibraryMissingDataDirectory(t *testing.T) {
	db, client, err := testdb.New(t)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	testutil.SetConfig(t, configuration.Config{DataPath: filepath.Join(t.TempDir(), "missing")})

	assert.Error(t, ScanLibrary(context.Background(), client))
}
