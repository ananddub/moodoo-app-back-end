-- +goose Up
CREATE TABLE IF NOT EXISTS resource_views (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_id UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    viewed_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS resource_views_user ON resource_views(user_id);

-- +goose Down
DROP TABLE IF EXISTS resource_views CASCADE;
