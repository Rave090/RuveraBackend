-- Extend products with display / metadata fields
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS original_price FLOAT8,
    ADD COLUMN IF NOT EXISTS is_discounted  BOOLEAN  NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS tags           TEXT[]   NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS badge          TEXT,
    ADD COLUMN IF NOT EXISTS volume         TEXT,
    ADD COLUMN IF NOT EXISTS skin_type      TEXT,
    ADD COLUMN IF NOT EXISTS ingredients    TEXT,
    ADD COLUMN IF NOT EXISTS theme_color    TEXT,
    ADD COLUMN IF NOT EXISTS accent_color   TEXT;

-- Expand the category allowlist to include eye-care and mask
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_category_check;
ALTER TABLE products ADD CONSTRAINT products_category_check
    CHECK (category IN ('cleanser','moisturizer','serum','sunscreen','toner','treatment','other','eye-care','mask'));

-- Product reviews table
CREATE TABLE IF NOT EXISTS product_reviews (
    id          TEXT        PRIMARY KEY,
    product_id  TEXT        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    author_name TEXT        NOT NULL,
    rating      INT         NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text        TEXT        NOT NULL,
    date        TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_reviews_product_id ON product_reviews (product_id);

-- Full-text search index for product list queries
CREATE INDEX IF NOT EXISTS idx_products_name_brand ON products USING gin(
    to_tsvector('english', coalesce(name, '') || ' ' || coalesce(brand, ''))
) WHERE deleted_at IS NULL;
