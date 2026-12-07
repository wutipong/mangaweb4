-- Runs once when the PostgreSQL data volume is first created.
-- The `manga` database, shared by the backend and the frontend, is created by the postgres image via POSTGRES_DB,
-- so this file is a convenient place for extensions / seed data.

\connect manga

-- Useful extensions for text search / fuzzy matching on manga titles & tags.
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- NOTE: The backend creates/maintains its own schema (`public`) at startup via ent
-- (see backend/database/database.go -> CreateSchema). Better Auth creates and migrates
-- its own `auth` schema when the frontend starts. No table DDL is needed here.
