CREATE TABLE IF NOT EXISTS user_product_favourites (
    user_id    TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id TEXT        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_favourites_user_id ON user_product_favourites (user_id);
