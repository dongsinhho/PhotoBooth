CREATE TABLE cloud_bootstrap (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton = TRUE),
    consumed BOOLEAN NOT NULL DEFAULT FALSE,
    consumed_at TIMESTAMPTZ
);
INSERT INTO cloud_bootstrap(singleton, consumed) VALUES(TRUE, FALSE);

ALTER TABLE stations ADD CONSTRAINT stations_tenant_store_id_unique UNIQUE (tenant_id, store_id, id);
ALTER TABLE stations ALTER COLUMN public_key SET NOT NULL;

CREATE TABLE accounts (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email TEXT NOT NULL,
    password_hash BYTEA NOT NULL,
    role TEXT NOT NULL DEFAULT 'owner' CHECK (role IN ('owner', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, email)
);
CREATE UNIQUE INDEX accounts_email_global_idx ON accounts (LOWER(email));

CREATE TABLE account_sessions (
    token_hash BYTEA PRIMARY KEY,
    account_id TEXT NOT NULL,
    tenant_id TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (tenant_id, account_id) REFERENCES accounts(tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX account_sessions_expiry_idx ON account_sessions(expires_at);

CREATE TABLE station_enrollments (
    id TEXT PRIMARY KEY,
    pairing_code_hash BYTEA NOT NULL UNIQUE,
    poll_secret_hash BYTEA NOT NULL,
    display_name TEXT NOT NULL,
    public_key BYTEA NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paired', 'expired', 'cancelled')),
    tenant_id TEXT,
    store_id TEXT,
    station_id TEXT,
    expires_at TIMESTAMPTZ NOT NULL,
    paired_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (tenant_id, store_id) REFERENCES stores(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, store_id, station_id) REFERENCES stations(tenant_id, store_id, id) ON DELETE CASCADE
);
CREATE INDEX station_enrollments_expiry_idx ON station_enrollments(expires_at);

CREATE TABLE station_challenges (
    nonce_hash BYTEA PRIMARY KEY,
    station_id TEXT NOT NULL REFERENCES stations(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX station_challenges_expiry_idx ON station_challenges(expires_at);

CREATE TABLE station_sessions (
    token_hash BYTEA PRIMARY KEY,
    station_id TEXT NOT NULL,
    tenant_id TEXT NOT NULL,
    store_id TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (tenant_id, store_id, station_id) REFERENCES stations(tenant_id, store_id, id) ON DELETE CASCADE
);
CREATE INDEX station_sessions_expiry_idx ON station_sessions(expires_at);

CREATE INDEX stations_active_tenant_idx ON stations(tenant_id, store_id) WHERE status = 'active';
