CREATE TABLE IF NOT EXISTS pull_requests (
    pr_id UUID PRIMARY KEY,
    pr_name VARCHAR(100) NOT NULL,
    author_id UUID NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    status VARCHAR(15) NOT NULL DEFAULT 'OPEN',
    need_more_reviewers BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    merged_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_pull_requests_author ON pull_requests(author_id);
CREATE INDEX IF NOT EXISTS idx_pull_requests_status ON pull_requests(status);