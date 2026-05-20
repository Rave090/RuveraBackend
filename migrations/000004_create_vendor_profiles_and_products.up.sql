CREATE TABLE IF NOT EXISTS vendor_profiles (
    user_id       TEXT        PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    shop_name     TEXT        NOT NULL DEFAULT '',
    description   TEXT,
    contact_email TEXT,
    contact_phone TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS products (
    id             TEXT        PRIMARY KEY,
    vendor_id      TEXT        NOT NULL REFERENCES users(id),
    name           TEXT        NOT NULL,
    description    TEXT,
    price          FLOAT8      NOT NULL,
    currency       TEXT        NOT NULL DEFAULT 'NPR',
    category       TEXT        NOT NULL CHECK (category IN ('cleanser','moisturizer','serum','sunscreen','toner','treatment','other')),
    image_url      TEXT,
    in_stock       BOOLEAN     NOT NULL DEFAULT true,
    brand          TEXT,
    rating         FLOAT8      NOT NULL DEFAULT 0,
    review_count   INT         NOT NULL DEFAULT 0,
    is_trending    BOOLEAN     NOT NULL DEFAULT false,
    is_best_seller BOOLEAN     NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_vendor_id    ON products (vendor_id);
CREATE INDEX IF NOT EXISTS idx_products_category     ON products (category) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_trending     ON products (rating DESC, review_count DESC) WHERE deleted_at IS NULL AND is_trending = true;
CREATE INDEX IF NOT EXISTS idx_products_best_seller  ON products (rating DESC, review_count DESC) WHERE deleted_at IS NULL AND is_best_seller = true;
