package testdb

import (
	"context"
	"net/url"
	"os"
	"testing"

	"github.com/mangaweb4/mangaweb4-backend/database"
	"github.com/mangaweb4/mangaweb4-backend/ent"
)

// UseGlobalDatabase points the process-wide database used by the gRPC servers
// (see the database package) to a fresh, migrated schema and returns a client for seeding
// and inspecting data. The test is skipped when MANGAWEB_TEST_DB is not set, because the
// schema is selected through the PostgreSQL connection string.
func UseGlobalDatabase(t testing.TB) *ent.Client {
	t.Helper()

	dsn := os.Getenv(EnvName)
	if dsn == "" {
		t.Skipf("%s is not set", EnvName)
	}

	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatalf("%s must be a postgres:// URL to select a schema", EnvName)
	}

	cfg, err := createPostgresSchema(t, dsn)
	if err != nil {
		t.Fatal(err)
	}

	q := u.Query()
	q.Set("search_path", cfg.RuntimeParams["search_path"])
	u.RawQuery = q.Encode()

	ctx := context.Background()
	if err = database.Open(ctx, u.String()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)

	if err = database.CreateSchema(ctx); err != nil {
		t.Fatal(err)
	}

	client := database.CreateEntClient()
	t.Cleanup(func() { _ = client.Close() })

	return client
}
