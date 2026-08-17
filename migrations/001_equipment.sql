CREATE TABLE IF NOT EXISTS equipment(id uuid PRIMARY KEY,serial text NOT NULL UNIQUE,status text NOT NULL,studio_id text NOT NULL,maintenance_start timestamptz,version bigint NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS acceptance_checks(id bigserial PRIMARY KEY,equipment_id uuid NOT NULL REFERENCES equipment(id),name text NOT NULL,critical boolean NOT NULL,passed boolean NOT NULL,note text NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS intake_batches(idempotency_key text PRIMARY KEY,payload_digest text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
