
CREATE TABLE auth_providers (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider VARCHAR(50) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT check_provider
        CHECK (provider IN ('github', 'yandex', 'telegram')),

    CONSTRAINT unique_provider_user
        UNIQUE (provider, provider_user_id),

    CONSTRAINT unique_user_provider
        UNIQUE (user_id, provider)
);
