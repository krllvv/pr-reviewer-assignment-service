CREATE TABLE IF NOT EXISTS pr_reviewers (
    pr_id UUID NOT NULL REFERENCES pull_requests(pr_id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    PRIMARY KEY (pr_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_pr_reviewers_pr ON pr_reviewers(pr_id);
CREATE INDEX IF NOT EXISTS idx_pr_reviewers_user ON pr_reviewers(user_id);