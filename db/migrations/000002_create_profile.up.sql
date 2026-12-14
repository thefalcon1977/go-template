CREATE TABLE profiles (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,

    first_name VARCHAR(100),
    last_name VARCHAR(100),
    bio VARCHAR(500),

    -- Object storage reference, not the actual image
    avatar_key TEXT,
    avatar_content_type VARCHAR(100),
    avatar_size_bytes BIGINT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT profile_avatar_size_check
        CHECK (avatar_size_bytes IS NULL OR avatar_size_bytes >= 0),

    CONSTRAINT profile_avatar_metadata_check
        CHECK (
            (
                avatar_key IS NULL
                AND avatar_content_type IS NULL
                AND avatar_size_bytes IS NULL
            )
            OR
            (
                avatar_key IS NOT NULL
                AND avatar_content_type IS NOT NULL
                AND avatar_size_bytes IS NOT NULL
            )
        )
);