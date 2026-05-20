DROP INDEX IF EXISTS idx_products_name_brand;
DROP INDEX IF EXISTS idx_product_reviews_product_id;
DROP TABLE IF EXISTS product_reviews;

ALTER TABLE products DROP CONSTRAINT IF EXISTS products_category_check;
ALTER TABLE products ADD CONSTRAINT products_category_check
    CHECK (category IN ('cleanser','moisturizer','serum','sunscreen','toner','treatment','other'));

ALTER TABLE products
    DROP COLUMN IF EXISTS original_price,
    DROP COLUMN IF EXISTS is_discounted,
    DROP COLUMN IF EXISTS tags,
    DROP COLUMN IF EXISTS badge,
    DROP COLUMN IF EXISTS volume,
    DROP COLUMN IF EXISTS skin_type,
    DROP COLUMN IF EXISTS ingredients,
    DROP COLUMN IF EXISTS theme_color,
    DROP COLUMN IF EXISTS accent_color;
