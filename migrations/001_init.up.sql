CREATE TABLE calculations (
    id          BIGSERIAL PRIMARY KEY,
    calc_type   TEXT        NOT NULL,
    input       JSONB       NOT NULL,
    result      JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);