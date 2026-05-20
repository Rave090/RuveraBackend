ALTER TABLE skin_analyses
    DROP COLUMN IF EXISTS analysed_at,
    DROP COLUMN IF EXISTS confidence;
