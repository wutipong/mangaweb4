package server

import (
	"context"
	"testing"
	"time"

	"github.com/mangaweb4/mangaweb4-backend/ent"
	"github.com/mangaweb4/mangaweb4-backend/ent/progress"
	"github.com/mangaweb4/mangaweb4-backend/grpc"
	"github.com/mangaweb4/mangaweb4-backend/internal/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testUser = "reader@example.com"

// seedManga creates active, visible items named "item-1" ... "item-n" with a growing page count.
func seedManga(t *testing.T, client *ent.Client, n int) []*ent.Meta {
	t.Helper()

	ctx := context.Background()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	items := make([]*ent.Meta, n)
	for i := range n {
		items[i] = client.Meta.Create().
			SetName("item-" + string(rune('a'+i))).
			SetFileIndices(make([]int, i+1)).
			SetCreateTime(base.Add(time.Duration(i) * time.Hour)).
			SaveX(ctx)
	}

	return items
}

func TestMangaServerList(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &MangaServer{}

	items := seedManga(t, client, 5)
	client.Meta.Create().SetName("inactive").SetActive(false).SaveX(ctx)

	u := client.User.Create().SetEmail(testUser).SaveX(ctx)
	favTag := client.Tag.Create().SetName("fav-tag").SaveX(ctx)
	u.Update().AddFavoriteItems(items[0]).AddFavoriteTags(favTag).ExecX(ctx)
	items[1].Update().AddTags(favTag).ExecX(ctx)
	client.Progress.Create().SetUser(u).SetItem(items[2]).SetPage(4).SetMax(6).SaveX(ctx)

	list := func(req *grpc.MangaListRequest) *grpc.MangaListResponse {
		req.User = testUser
		req.Sort = grpc.SortField_SORT_FIELD_NAME
		resp, err := s.List(ctx, req)
		require.NoError(t, err)

		return resp
	}

	t.Run("pages and total page count", func(t *testing.T) {
		resp := list(&grpc.MangaListRequest{ItemPerPage: 2})
		assert.Equal(t, int32(3), resp.TotalPage)
		require.Len(t, resp.Items, 2)
		assert.Equal(t, "item-a", resp.Items[0].Name)
		assert.Equal(t, "item-b", resp.Items[1].Name)

		resp = list(&grpc.MangaListRequest{ItemPerPage: 2, Page: 2})
		require.Len(t, resp.Items, 1)
		assert.Equal(t, "item-e", resp.Items[0].Name)
	})

	t.Run("an exact multiple does not add an empty page", func(t *testing.T) {
		assert.Equal(t, int32(1), list(&grpc.MangaListRequest{ItemPerPage: 5}).TotalPage)
	})

	t.Run("per user flags", func(t *testing.T) {
		resp := list(&grpc.MangaListRequest{ItemPerPage: 10})
		require.Len(t, resp.Items, 5)

		assert.True(t, resp.Items[0].IsFavorite)
		assert.False(t, resp.Items[1].IsFavorite)
		assert.True(t, resp.Items[1].HasFavoriteTag)
		assert.False(t, resp.Items[0].HasFavoriteTag)

		assert.True(t, resp.Items[2].IsRead)
		assert.Equal(t, int32(4), resp.Items[2].CurrentPage)
		assert.Equal(t, int32(6), resp.Items[2].MaxProgress)
		assert.False(t, resp.Items[3].IsRead)
		assert.Equal(t, int32(4), resp.Items[3].PageCount)
	})

	t.Run("another user does not see the progress", func(t *testing.T) {
		resp, err := s.List(ctx, &grpc.MangaListRequest{
			User: "someone-else@example.com", ItemPerPage: 10, Sort: grpc.SortField_SORT_FIELD_NAME,
		})
		require.NoError(t, err)
		for _, item := range resp.Items {
			assert.False(t, item.IsRead)
			assert.False(t, item.IsFavorite)
		}
	})

	t.Run("filter and search", func(t *testing.T) {
		resp := list(&grpc.MangaListRequest{ItemPerPage: 10, Filter: grpc.Filter_FILTER_FAVORITE_ITEMS})
		require.Len(t, resp.Items, 1)
		assert.Equal(t, "item-a", resp.Items[0].Name)

		resp = list(&grpc.MangaListRequest{ItemPerPage: 10, Search: "ITEM-D"})
		require.Len(t, resp.Items, 1)
		assert.Equal(t, "item-d", resp.Items[0].Name)
	})
}

func TestMangaServerSetFavorite(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &MangaServer{}
	m := seedManga(t, client, 1)[0]

	resp, err := s.SetFavorite(ctx, &grpc.MangaSetFavoriteRequest{User: testUser, Id: int32(m.ID), Favorite: true})
	require.NoError(t, err)
	assert.True(t, resp.Favorite)
	assert.Equal(t, m.Name, resp.Name)

	u := client.User.Query().OnlyX(ctx)
	assert.Equal(t, 1, u.QueryFavoriteItems().CountX(ctx))

	// Setting it twice stays a single favorite.
	_, err = s.SetFavorite(ctx, &grpc.MangaSetFavoriteRequest{User: testUser, Id: int32(m.ID), Favorite: true})
	require.NoError(t, err)
	assert.Equal(t, 1, u.QueryFavoriteItems().CountX(ctx))

	_, err = s.SetFavorite(ctx, &grpc.MangaSetFavoriteRequest{User: testUser, Id: int32(m.ID), Favorite: false})
	require.NoError(t, err)
	assert.Equal(t, 0, u.QueryFavoriteItems().CountX(ctx))

	_, err = s.SetFavorite(ctx, &grpc.MangaSetFavoriteRequest{User: testUser, Id: 9999, Favorite: true})
	assert.Error(t, err)
}

func TestMangaServerSetProgress(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &MangaServer{}
	m := seedManga(t, client, 1)[0]

	set := func(page int32) *ent.Progress {
		resp, err := s.SetProgress(ctx, &grpc.MangaSetProgressRequest{User: testUser, Id: int32(m.ID), Page: page})
		require.NoError(t, err)
		assert.True(t, resp.Succeed)
		assert.Equal(t, page, resp.Page)

		return client.Progress.Query().Where(progress.ItemID(m.ID)).OnlyX(ctx)
	}

	p := set(3)
	assert.Equal(t, 3, p.Page)
	assert.Equal(t, 3, p.Max, "the first record starts with the page as the furthest page")

	p = set(7)
	assert.Equal(t, 7, p.Page)
	assert.Equal(t, 7, p.Max)

	// Going back changes the current page but keeps the furthest page read.
	p = set(2)
	assert.Equal(t, 2, p.Page)
	assert.Equal(t, 7, p.Max)

	assert.Equal(t, 1, client.Progress.Query().CountX(ctx), "a single progress record per user and item")

	_, err := s.SetProgress(ctx, &grpc.MangaSetProgressRequest{User: testUser, Id: 9999, Page: 1})
	assert.Error(t, err)
}

func TestMangaServerDetail(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &MangaServer{}

	items := seedManga(t, client, 2)
	u := client.User.Create().SetEmail(testUser).SaveX(ctx)
	favTag := client.Tag.Create().SetName("fav").SaveX(ctx)
	hiddenTag := client.Tag.Create().SetName("secret").SetHidden(true).SaveX(ctx)
	items[1].Update().AddTags(favTag, hiddenTag).ExecX(ctx)
	u.Update().AddFavoriteItems(items[1]).AddFavoriteTags(favTag).ExecX(ctx)
	client.Progress.Create().SetUser(u).SetItem(items[1]).SetPage(1).SetMax(2).SaveX(ctx)

	resp, err := s.Detail(ctx, &grpc.MangaDetailRequest{User: testUser, Id: int32(items[1].ID)})
	require.NoError(t, err)

	assert.Equal(t, items[1].Name, resp.Name)
	assert.True(t, resp.Favorite)
	assert.Equal(t, int32(2), resp.PageCount)
	assert.Equal(t, int32(1), resp.CurrentPage)

	tags := map[string]*grpc.MangaDetailResponseTagItem{}
	for _, tg := range resp.Tags {
		tags[tg.Name] = tg
	}
	require.Len(t, tags, 2)
	assert.True(t, tags["fav"].IsFavorite)
	assert.False(t, tags["fav"].IsHidden)
	assert.True(t, tags["secret"].IsHidden)
	assert.False(t, tags["secret"].IsFavorite)

	t.Run("every view is recorded in the history", func(t *testing.T) {
		assert.Equal(t, 1, u.QueryHistories().CountX(ctx))

		_, err := s.Detail(ctx, &grpc.MangaDetailRequest{User: testUser, Id: int32(items[0].ID)})
		require.NoError(t, err)
		assert.Equal(t, 2, u.QueryHistories().CountX(ctx))
	})

	t.Run("unknown item", func(t *testing.T) {
		_, err := s.Detail(ctx, &grpc.MangaDetailRequest{User: testUser, Id: 9999})
		assert.Error(t, err)
	})
}

func TestHistoryServerListIgnoresOtherUsers(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &HistoryServer{}

	items := seedManga(t, client, 3)
	reader := client.User.Create().SetEmail(testUser).SaveX(ctx)
	other := client.User.Create().SetEmail("other@example.com").SaveX(ctx)

	client.History.Create().SetUser(reader).SetItem(items[0]).SaveX(ctx)
	for _, m := range items {
		client.History.Create().SetUser(other).SetItem(m).SaveX(ctx)
	}

	resp, err := s.List(ctx, &grpc.HistoryListRequest{User: testUser, ItemPerPage: 1})
	require.NoError(t, err)
	assert.Len(t, resp.Items, 1)
	assert.Equal(t, int32(1), resp.TotalPage, "only the history of the requesting user is counted")
}

func TestListWithoutItemPerPage(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)

	items := seedManga(t, client, 3)
	u := client.User.Create().SetEmail(testUser).SaveX(ctx)
	for _, m := range items {
		client.History.Create().SetUser(u).SetItem(m).SaveX(ctx)
	}

	t.Run("manga", func(t *testing.T) {
		resp, err := (&MangaServer{}).List(ctx, &grpc.MangaListRequest{User: testUser})
		require.NoError(t, err)
		assert.Len(t, resp.Items, 3)
		assert.Equal(t, int32(1), resp.TotalPage)
	})

	t.Run("history", func(t *testing.T) {
		resp, err := (&HistoryServer{}).List(ctx, &grpc.HistoryListRequest{User: testUser})
		require.NoError(t, err)
		assert.Len(t, resp.Items, 3)
		assert.Equal(t, int32(1), resp.TotalPage)
	})

	t.Run("tag", func(t *testing.T) {
		client.Tag.Create().SetName("tag").SaveX(ctx)

		resp, err := (&TagServer{}).List(ctx, &grpc.TagListRequest{User: testUser})
		require.NoError(t, err)
		assert.Len(t, resp.Items, 1)
		assert.Equal(t, int32(1), resp.TotalPage)
	})
}

func TestTagServerListTotalPage(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &TagServer{}

	for _, n := range []string{"a", "b", "c", "d"} {
		client.Tag.Create().SetName(n).SaveX(ctx)
	}

	cases := []struct {
		perPage  int32
		expected int32
	}{
		{2, 2},
		{3, 2},
		{4, 1},
		{10, 1},
	}

	for _, c := range cases {
		resp, err := s.List(ctx, &grpc.TagListRequest{User: testUser, ItemPerPage: c.perPage})
		require.NoError(t, err)
		assert.Equal(t, c.expected, resp.TotalPage, "itemPerPage=%d", c.perPage)
	}

	resp, err := s.List(ctx, &grpc.TagListRequest{User: testUser, ItemPerPage: 2, Search: "zzz"})
	require.NoError(t, err)
	assert.Equal(t, int32(0), resp.TotalPage)
	assert.Empty(t, resp.Items)
}

func TestHistoryServerList(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &HistoryServer{}

	items := seedManga(t, client, 3)
	u := client.User.Create().SetEmail(testUser).SaveX(ctx)
	favTag := client.Tag.Create().SetName("fav").SaveX(ctx)
	u.Update().AddFavoriteItems(items[2]).AddFavoriteTags(favTag).ExecX(ctx)
	items[1].Update().AddTags(favTag).ExecX(ctx)

	base := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	for i, m := range items {
		client.History.Create().SetUser(u).SetItem(m).SetCreateTime(base.Add(time.Duration(i) * time.Hour)).SaveX(ctx)
	}

	resp, err := s.List(ctx, &grpc.HistoryListRequest{User: testUser, ItemPerPage: 2})
	require.NoError(t, err)

	require.Len(t, resp.Items, 2)
	assert.Equal(t, int32(2), resp.TotalPage)
	assert.Equal(t, "item-c", resp.Items[0].Name, "most recent first")
	assert.True(t, resp.Items[0].IsFavorite)
	assert.Equal(t, "item-b", resp.Items[1].Name)
	assert.True(t, resp.Items[1].HasFavoriteTag)
	assert.True(t, resp.Items[1].AccessTime.AsTime().Equal(base.Add(time.Hour)))

	resp, err = s.List(ctx, &grpc.HistoryListRequest{User: testUser, ItemPerPage: 2, Page: 1})
	require.NoError(t, err)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "item-a", resp.Items[0].Name)
}

func TestUserServerInfo(t *testing.T) {
	ctx := context.Background()
	client := testdb.UseGlobalDatabase(t)
	s := &UserServer{}

	items := seedManga(t, client, 2)
	hidden := client.Meta.Create().SetName("hidden").SetHidden(true).SaveX(ctx)
	inactive := client.Meta.Create().SetName("inactive").SetActive(false).SaveX(ctx)

	favTag := client.Tag.Create().SetName("fav").SaveX(ctx)
	hiddenTag := client.Tag.Create().SetName("secret").SetHidden(true).SaveX(ctx)

	u := client.User.Create().SetEmail(testUser).SaveX(ctx)
	u.Update().
		AddFavoriteItems(items[0], items[1], hidden, inactive).
		AddFavoriteTags(favTag, hiddenTag).
		ExecX(ctx)
	client.Progress.Create().SetUser(u).SetItem(items[0]).SetPage(1).SaveX(ctx)

	resp, err := s.Info(ctx, &grpc.UserInfoRequest{User: testUser})
	require.NoError(t, err)

	assert.Equal(t, int32(u.ID), resp.UserId)
	assert.Equal(t, int32(2), resp.FavoriteItemCount, "hidden and inactive items are not counted")
	assert.Equal(t, int32(1), resp.FavoriteTagCount, "hidden tags are not counted")
	assert.Equal(t, int32(1), resp.ReadItemCount)
}
