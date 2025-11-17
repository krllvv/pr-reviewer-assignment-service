package domain

import (
	"github.com/google/uuid"
	"time"
)

type StatusPR string

const (
	StatusOPEN   StatusPR = "OPEN"
	StatusMERGED StatusPR = "MERGED"
)

type PullRequest struct {
	PullRequestID        uuid.UUID
	PullRequestName      string
	AuthorID             uuid.UUID
	Status               StatusPR
	AssignedReviewersIDs []uuid.UUID
	NeedMoreReviewers    bool
	CreatedAt            time.Time
	MergedAt             time.Time
}

type PullRequestShort struct {
	PullRequestID   uuid.UUID
	PullRequestName string
	AuthorID        uuid.UUID
	Status          StatusPR
}
