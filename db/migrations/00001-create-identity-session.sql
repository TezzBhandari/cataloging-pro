-- Liquibase SQL change log for cataloging-pro
-- Creates oauth_providers tables

CREATE TABLE IF NOT EXISTS oauth_identities (
    id UUID PRIMARY KEY,
    provider VARCHAR(128) NOT NULL,
    provider_user_id VARCHAR(128) NOT NULL,
    email VARCHAR(200) NOT NULL,
    email_verified BOOLEAN NOT NULL,
    schema_name VARCHAR(128) NOT NULL,
    tenant_id VARCHAR(128) NOT NULL,
    role VARCHAR(128) NOT NULL,
    firstname VARCHAR(128) NOT NULL,
    lastname VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT oauth_providers_provider_provider_user_id_key UNIQUE (provider, provider_user_id)
);
