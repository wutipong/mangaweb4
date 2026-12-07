package user

import (
	"context"
	"testing"

	"github.com/mangaweb4/mangaweb4-backend/internal/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	ctx := context.Background()
	db, client, err := testdb.New(t)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	t.Run("creates the user on first use and returns the same user afterwards", func(t *testing.T) {
		first, err := GetUser(ctx, client, "alice@example.com")
		require.NoError(t, err)
		assert.Equal(t, "alice@example.com", first.Email)
		assert.True(t, first.Active)

		second, err := GetUser(ctx, client, "alice@example.com")
		require.NoError(t, err)
		assert.Equal(t, first.ID, second.ID)
	})

	t.Run("an empty email maps to the default user", func(t *testing.T) {
		u, err := GetUser(ctx, client, "")
		require.NoError(t, err)
		assert.Equal(t, DEFAULT_EMAIL, u.Email)

		again, err := GetUser(ctx, client, DEFAULT_EMAIL)
		require.NoError(t, err)
		assert.Equal(t, u.ID, again.ID)
	})

	t.Run("different emails are different users", func(t *testing.T) {
		a, err := GetUser(ctx, client, "a@example.com")
		require.NoError(t, err)
		b, err := GetUser(ctx, client, "b@example.com")
		require.NoError(t, err)
		assert.NotEqual(t, a.ID, b.ID)

		count, err := client.User.Query().Count(ctx)
		require.NoError(t, err)
		assert.Equal(t, 4, count)
	})
}
