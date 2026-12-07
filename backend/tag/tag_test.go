package tag

import (
	"context"
	"testing"
	"time"

	"github.com/mangaweb4/mangaweb4-backend/ent"
	"github.com/mangaweb4/mangaweb4-backend/grpc"
	"github.com/mangaweb4/mangaweb4-backend/internal/testdb"
	"github.com/mangaweb4/mangaweb4-backend/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newClient(t *testing.T) *ent.Client {
	t.Helper()

	db, client, err := testdb.New(t)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	return client
}

func names(tags []*ent.Tag) []string {
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = t.Name
	}

	return out
}

func metaNames(items []*ent.Meta) []string {
	out := make([]string, len(items))
	for i, m := range items {
		out[i] = m.Name
	}

	return out
}

func TestReadWriteTag(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)

	assert.False(t, IsTagExist(ctx, client, "a"))
	_, err := Read(ctx, client, "a")
	assert.Error(t, err)

	require.NoError(t, Write(ctx, client, &ent.Tag{Name: "a"}))
	assert.True(t, IsTagExist(ctx, client, "a"))

	got, err := Read(ctx, client, "a")
	require.NoError(t, err)
	assert.False(t, got.Hidden)

	// Writing an existing tag updates it instead of failing on the unique name.
	require.NoError(t, Write(ctx, client, &ent.Tag{Name: "a", Hidden: true}))
	got, err = Read(ctx, client, "a")
	require.NoError(t, err)
	assert.True(t, got.Hidden)

	count, err := client.Tag.Query().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestReadAllOrderedByName(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)

	for _, n := range []string{"c", "a", "b"} {
		client.Tag.Create().SetName(n).SaveX(ctx)
	}

	tags, err := ReadAll(ctx, client)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, names(tags))
}

func TestCreateQueryInvalidParams(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	u, err := user.GetUser(ctx, client, "")
	require.NoError(t, err)

	query, err := CreateQuery(client, u, QueryParams{Filter: grpc.Filter_FILTER_FAVORITE_ITEMS})
	assert.Error(t, err)
	assert.Nil(t, query)

	query, err = CreateQuery(client, u, QueryParams{Sort: grpc.SortField_SORT_FIELD_PAGECOUNT})
	assert.Error(t, err)
	assert.Nil(t, query)

	_, err = ReadPage(ctx, client, u, QueryParams{Sort: grpc.SortField_SORT_FIELD_CREATION_TIME})
	assert.Error(t, err)

	_, err = Count(ctx, client, u, QueryParams{Filter: grpc.Filter_FILTER_FAVORITE_ITEMS})
	assert.Error(t, err)
}

func TestReadPageSorting(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	u, err := user.GetUser(ctx, client, "")
	require.NoError(t, err)

	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	// Item counts and update times are deliberately in a different order than the names.
	alpha := client.Tag.Create().SetName("alpha").SetLastUpdate(base.Add(2 * time.Hour)).SaveX(ctx)
	beta := client.Tag.Create().SetName("beta").SetLastUpdate(base.Add(3 * time.Hour)).SaveX(ctx)
	gamma := client.Tag.Create().SetName("gamma").SetLastUpdate(base.Add(1 * time.Hour)).SaveX(ctx)

	for i, n := range []string{"m1", "m2", "m3"} {
		m := client.Meta.Create().SetName(n).SaveX(ctx)
		beta.Update().AddMeta(m).ExecX(ctx)
		if i < 2 {
			gamma.Update().AddMeta(m).ExecX(ctx)
		}
		if i < 1 {
			alpha.Update().AddMeta(m).ExecX(ctx)
		}
	}

	cases := []struct {
		name     string
		sort     grpc.SortField
		order    grpc.SortOrder
		expected []string
	}{
		{"name asc", grpc.SortField_SORT_FIELD_NAME, grpc.SortOrder_SORT_ORDER_ASCENDING, []string{"alpha", "beta", "gamma"}},
		{"name desc", grpc.SortField_SORT_FIELD_NAME, grpc.SortOrder_SORT_ORDER_DESCENDING, []string{"gamma", "beta", "alpha"}},
		{"item count asc", grpc.SortField_SORT_FIELD_ITEMCOUNT, grpc.SortOrder_SORT_ORDER_ASCENDING, []string{"alpha", "gamma", "beta"}},
		{"item count desc", grpc.SortField_SORT_FIELD_ITEMCOUNT, grpc.SortOrder_SORT_ORDER_DESCENDING, []string{"beta", "gamma", "alpha"}},
		{"last update asc", grpc.SortField_SORT_FIELD_LAST_UPDATE, grpc.SortOrder_SORT_ORDER_ASCENDING, []string{"gamma", "alpha", "beta"}},
		{"last update desc", grpc.SortField_SORT_FIELD_LAST_UPDATE, grpc.SortOrder_SORT_ORDER_DESCENDING, []string{"beta", "alpha", "gamma"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tags, err := ReadPage(ctx, client, u, QueryParams{Sort: c.sort, Order: c.order, ItemPerPage: 10})
			require.NoError(t, err)
			assert.Equal(t, c.expected, names(tags))
		})
	}

	t.Run("pagination keeps the sort order", func(t *testing.T) {
		params := QueryParams{
			Sort:        grpc.SortField_SORT_FIELD_NAME,
			Order:       grpc.SortOrder_SORT_ORDER_ASCENDING,
			ItemPerPage: 2,
		}

		tags, err := ReadPage(ctx, client, u, params)
		require.NoError(t, err)
		assert.Equal(t, []string{"alpha", "beta"}, names(tags))

		params.Page = 1
		tags, err = ReadPage(ctx, client, u, params)
		require.NoError(t, err)
		assert.Equal(t, []string{"gamma"}, names(tags))
	})
}

func TestCreateMetaQuery(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)

	u, err := user.GetUser(ctx, client, "")
	require.NoError(t, err)
	other, err := user.GetUser(ctx, client, "other@example.com")
	require.NoError(t, err)

	target := client.Tag.Create().SetName("target").SaveX(ctx)
	favTag := client.Tag.Create().SetName("fav-tag").SaveX(ctx)
	u.Update().AddFavoriteTags(favTag).ExecX(ctx)
	other.Update().AddFavoriteTags(target).ExecX(ctx)

	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	create := func(name string, pages int, offset time.Duration) *ent.MetaCreate {
		return client.Meta.Create().
			SetName(name).
			SetFileIndices(make([]int, pages)).
			SetCreateTime(base.Add(offset)).
			AddTags(target)
	}

	favItem := create("Naruto vol 1", 3, 0).SaveX(ctx)
	create("Naruto vol 2", 1, time.Hour).AddTags(favTag).SaveX(ctx)
	create("Bleach", 2, 2*time.Hour).SaveX(ctx)
	create("Inactive", 1, 3*time.Hour).SetActive(false).SaveX(ctx)
	create("Hidden", 1, 4*time.Hour).SetHidden(true).SaveX(ctx)
	// An item without the target tag must never show up.
	client.Meta.Create().SetName("Untagged").SaveX(ctx)
	u.Update().AddFavoriteItems(favItem).ExecX(ctx)

	read := func(q QueryMetaParams) []string {
		items, err := ReadMetaPage(ctx, client, target, u, q)
		require.NoError(t, err)

		return metaNames(items)
	}

	asc := grpc.SortOrder_SORT_ORDER_ASCENDING
	desc := grpc.SortOrder_SORT_ORDER_DESCENDING

	t.Run("excludes inactive, hidden and untagged items", func(t *testing.T) {
		assert.Equal(t,
			[]string{"Bleach", "Naruto vol 1", "Naruto vol 2"},
			read(QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_NAME, SortOrder: asc}))
	})

	t.Run("search name is case insensitive", func(t *testing.T) {
		assert.Equal(t,
			[]string{"Naruto vol 1", "Naruto vol 2"},
			read(QueryMetaParams{SearchName: "naruto", SortBy: grpc.SortField_SORT_FIELD_NAME, SortOrder: asc}))
	})

	t.Run("favorite items belong to the requesting user", func(t *testing.T) {
		assert.Equal(t, []string{"Naruto vol 1"},
			read(QueryMetaParams{Filter: grpc.Filter_FILTER_FAVORITE_ITEMS, SortBy: grpc.SortField_SORT_FIELD_NAME}))

		items, err := ReadMetaPage(ctx, client, target, other, QueryMetaParams{
			Filter: grpc.Filter_FILTER_FAVORITE_ITEMS, SortBy: grpc.SortField_SORT_FIELD_NAME,
		})
		require.NoError(t, err)
		assert.Empty(t, items)
	})

	t.Run("favorite tags", func(t *testing.T) {
		assert.Equal(t, []string{"Naruto vol 2"},
			read(QueryMetaParams{Filter: grpc.Filter_FILTER_FAVORITE_TAGS, SortBy: grpc.SortField_SORT_FIELD_NAME}))
	})

	t.Run("sort by creation time", func(t *testing.T) {
		assert.Equal(t, []string{"Bleach", "Naruto vol 2", "Naruto vol 1"},
			read(QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_CREATION_TIME, SortOrder: desc}))
	})

	t.Run("sort by page count", func(t *testing.T) {
		assert.Equal(t, []string{"Naruto vol 2", "Bleach", "Naruto vol 1"},
			read(QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_PAGECOUNT, SortOrder: asc}))
		assert.Equal(t, []string{"Naruto vol 1", "Bleach", "Naruto vol 2"},
			read(QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_PAGECOUNT, SortOrder: desc}))
	})

	t.Run("pagination", func(t *testing.T) {
		q := QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_NAME, SortOrder: asc, ItemPerPage: 2}
		assert.Equal(t, []string{"Bleach", "Naruto vol 1"}, read(q))
		q.Page = 1
		assert.Equal(t, []string{"Naruto vol 2"}, read(q))
	})

	t.Run("count ignores pagination parameters", func(t *testing.T) {
		count, err := MetaCount(ctx, client, target, u, QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_NAME})
		require.NoError(t, err)
		assert.Equal(t, 3, count)
	})

	t.Run("invalid sort field", func(t *testing.T) {
		_, err := ReadMetaPage(ctx, client, target, u, QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_ITEMCOUNT})
		assert.Error(t, err)

		_, err = MetaCount(ctx, client, target, u, QueryMetaParams{SortBy: grpc.SortField_SORT_FIELD_LAST_UPDATE})
		assert.Error(t, err)
	})
}
