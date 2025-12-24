CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS inventory_audit_logs (
    id uuid PRIMARY KEY,
    event_type varchar(64) NOT NULL,
    sku varchar(64) NOT NULL,
    payload jsonb NOT NULL,
    occurred_at timestamptz NOT NULL
);