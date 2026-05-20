CREATE TABLE IF NOT EXISTS skin_analyses (
    id                   TEXT        PRIMARY KEY,
    user_id              TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    oiliness             FLOAT8      NOT NULL,
    hydration            FLOAT8      NOT NULL,
    sensitivity          FLOAT8      NOT NULL,
    acne_score           FLOAT8      NOT NULL,
    pigmentation         FLOAT8      NOT NULL,
    wrinkle_score        FLOAT8      NOT NULL,
    skin_tone            TEXT        NOT NULL,
    hydration_score      INT         NOT NULL,
    hydration_label      TEXT        NOT NULL,
    overall_health_score INT         NOT NULL,
    skin_type            TEXT        NOT NULL CHECK (skin_type IN ('normal','dry','oily','combination','sensitive')),
    concerns             TEXT[]      NOT NULL DEFAULT '{}',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_skin_analyses_user_latest ON skin_analyses (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS skin_analysis_routine_steps (
    id               TEXT        PRIMARY KEY,
    analysis_id      TEXT        NOT NULL REFERENCES skin_analyses(id) ON DELETE CASCADE,
    time_of_day      TEXT        NOT NULL CHECK (time_of_day IN ('morning','evening')),
    step_order       INT         NOT NULL,
    product_category TEXT        NOT NULL,
    instruction      TEXT        NOT NULL,
    product_name     TEXT,
    product_id       TEXT        REFERENCES products(id) ON DELETE SET NULL,
    generated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (analysis_id, time_of_day, step_order)
);

CREATE INDEX IF NOT EXISTS idx_routine_steps_analysis ON skin_analysis_routine_steps (analysis_id, time_of_day, step_order);
