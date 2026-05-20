CREATE TABLE IF NOT EXISTS banners (
    id         TEXT        PRIMARY KEY,
    image_url  TEXT        NOT NULL,
    title      TEXT        NOT NULL,
    subtitle   TEXT,
    cta_label  TEXT,
    cta_route  TEXT,
    expires_at TIMESTAMPTZ,
    is_active  BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_banners_active ON banners (is_active, expires_at) WHERE is_active = true;
