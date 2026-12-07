// Package testdb provides database clients for tests.
//
// When MANGAWEB_TEST_DB is set to a PostgreSQL connection string, every call to
// New creates a uniquely named schema in that database, runs the migration in it
// and drops it when the test finishes, so existing data in other schemas is never
// touched. When the variable is unset, an in-memory SQLite database is used.
package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"os"
	"testing"

	"entgo.io/ent/dialect"
	dialect_sql "entgo.io/ent/dialect/sql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/mangaweb4/mangaweb4-backend/ent"
	"github.com/mangaweb4/mangaweb4-backend/ent/enttest"
	_ "modernc.org/sqlite"
)

// EnvName is the environment variable holding the PostgreSQL connection string used by tests.
const EnvName = "MANGAWEB_TEST_DB"

// New returns a database handle and an ent client backed by an empty, migrated database.
func New(t testing.TB) (*sql.DB, *ent.Client, error) {
	if dsn := os.Getenv(EnvName); dsn != "" {
		return newPostgres(t, dsn)
	}

	return newSQLite(t)
}

func newSQLite(t testing.TB) (*sql.DB, *ent.Client, error) {
	db, err := sql.Open("sqlite", "file:ent?mode=memory&_fk=1&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, nil, err
	}

	client := enttest.NewClient(t, enttest.WithOptions(ent.Driver(dialect_sql.OpenDB(dialect.SQLite, db))))

	return db, client, nil
}

func newPostgres(t testing.TB, dsn string) (*sql.DB, *ent.Client, error) {
	cfg, err := createPostgresSchema(t, dsn)
	if err != nil {
		return nil, nil, err
	}

	db := stdlib.OpenDB(*cfg)

	client := enttest.NewClient(t, enttest.WithOptions(ent.Driver(dialect_sql.OpenDB(dialect.Postgres, db))))

	return db, client, nil
}

// createPostgresSchema creates an empty schema that is dropped when the test ends.
// The returned configuration resolves unqualified names in that schema.
func createPostgresSchema(t testing.TB, dsn string) (*pgx.ConnConfig, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	suffix := make([]byte, 8)
	if _, err = rand.Read(suffix); err != nil {
		return nil, err
	}
	schema := "test_" + hex.EncodeToString(suffix)

	admin := stdlib.OpenDB(*cfg)
	if _, err = admin.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
		_ = admin.Close()
		return nil, err
	}

	t.Cleanup(func() {
		if _, err := admin.ExecContext(context.Background(), `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Errorf("drop test schema %s: %v", schema, err)
		}
		_ = admin.Close()
	})

	// The test schema comes first so tables are created there; public is kept for extension functions (pg_trgm, uuid-ossp).
	cfg.RuntimeParams["search_path"] = schema + ",public"

	return cfg, nil
}
