-- Runs once when the PostgreSQL data volume is first created.
-- The `manga` database (used by the backend) is created by the postgres image via POSTGRES_DB.
-- The `auth` database (used by the frontend's Better Auth) is created here.

CREATE DATABASE auth;

\connect manga

-- Useful extensions for text search / fuzzy matching on manga titles & tags.
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- NOTE: The backend creates/maintains its own schema at startup via ent
-- (see backend/database/database.go -> CreateSchema). No table DDL is needed here.
-- Better Auth creates and migrates the `auth` database's tables when the frontend starts.
