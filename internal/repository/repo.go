package repository

import (
	"avitotech-task-autumn2025/internal/domain"
	"context"
	"github.com/google/uuid"
)

type PullRequestRepository interface {
	Create(ctx context.Context, pr *domain.PullRequest) error
	GetByID(ctx context.Context, prID uuid.UUID) (*domain.PullRequest, error)
	Update(ctx context.Context, pr *domain.PullRequest) error
	Exists(ctx context.Context, prID uuid.UUID) (bool, error)
}

type TeamRepository interface {
	Create(ctx context.Context, team domain.Team) error
	GetByName(ctx context.Context, teamName string) (*domain.Team, error)
	Exists(ctx context.Context, teamName string) (bool, error)
}

type UserRepository interface {
	CreateOrUpdate(ctx context.Context, user *domain.User) (*domain.User, error)
	GetByID(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	SetActive(ctx context.Context, userID uuid.UUID, isActive bool) error
	GetUserReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error)
	GetActiveTeamMembers(ctx context.Context, teamID, excludeID uuid.UUID) ([]domain.User, error)
}
