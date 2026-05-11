-- +goose Up
CREATE TABLE IF NOT EXISTS notifications (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    type         TEXT NOT NULL CHECK (type IN ('info', 'action', 'insight')),
    title        TEXT NOT NULL,
    message      TEXT NOT NULL,
    is_read      BOOLEAN NOT NULL DEFAULT false,
    metadata     JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS notifications_user_created ON notifications(user_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS notifications_user_created;
DROP TABLE IF EXISTS notifications CASCADE;
