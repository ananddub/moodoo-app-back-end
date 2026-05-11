-- +goose Up
CREATE TABLE IF NOT EXISTS user_reflections (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    body         TEXT NOT NULL,
    mood_name    TEXT,
    mood_x       INTEGER,
    mood_y       INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS user_reflections_user_workspace ON user_reflections(user_id, workspace_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS user_reflections CASCADE;
