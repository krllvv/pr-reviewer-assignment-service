package usecase

import (
	"avitotech-task-autumn2025/internal/domain"
	"avitotech-task-autumn2025/internal/repository"
	"context"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

func NewUserService(repo repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

func (s *UserService) SetIsActive(ctx context.Context, userID uuid.UUID, isActive bool) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, domain.NewDomainError(domain.ErrCodeNotFound, domain.ErrNotFound)
	}

	if err := s.repo.SetActive(ctx, userID, isActive); err != nil {
		s.logger.Error("failed to set user active status", zap.Error(err))
		return nil, err
	}

	user.IsActive = isActive
	s.logger.Info("user active status updated", zap.Any("user", user))

	return user, nil
}

func (s *UserService) GetReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error) {
	prs, err := s.repo.GetUserReviewPRs(ctx, userID)
	if err != nil {
		s.logger.Error("failed to get user review PRs", zap.Error(err))
		return nil, err
	}

	return prs, nil
}
