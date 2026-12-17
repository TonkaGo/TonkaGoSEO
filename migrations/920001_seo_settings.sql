-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS seo_settings (
    key        TEXT PRIMARY KEY,
    value      JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS seo_settings;
-- +goose StatementEnd
