CREATE TABLE IF NOT EXISTS users (
    user_id UUID PRIMARY KEY,
    username VARCHAR(100) NOT NULL,
    team_id UUID NOT NULL REFERENCES teams(team_id) ON DELETE RESTRICT,
    is_active BOOLEAN NOT NULL DEFAULT true
);

CREATE INDEX IF NOT EXISTS idx_users_active ON users(team_id, is_active);