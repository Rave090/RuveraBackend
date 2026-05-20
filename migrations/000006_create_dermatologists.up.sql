CREATE TABLE IF NOT EXISTS dermatologists (
    id               TEXT        PRIMARY KEY,
    name             TEXT        NOT NULL,
    specialization   TEXT        NOT NULL DEFAULT 'Dermatology',
    rating           FLOAT8      NOT NULL DEFAULT 0,
    review_count     INT         NOT NULL DEFAULT 0,
    avatar_url       TEXT,
    is_online        BOOLEAN     NOT NULL DEFAULT false,
    years_experience INT         NOT NULL DEFAULT 0,
    consultation_fee FLOAT8      NOT NULL DEFAULT 0,
    currency         TEXT        NOT NULL DEFAULT 'NPR',
    deleted_at       TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dermatologists_featured ON dermatologists (rating DESC, review_count DESC) WHERE deleted_at IS NULL;
