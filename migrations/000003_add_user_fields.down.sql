DROP INDEX IF EXISTS idx_users_active;

ALTER TABLE users
    DROP COLUMN IF EXISTS has_completed_onboarding,
    DROP COLUMN IF EXISTS deleted_at;
