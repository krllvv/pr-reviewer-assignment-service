package usecase

import (
	"avitotech-task-autumn2025/internal/domain"
	"avitotech-task-autumn2025/internal/repository"
	"context"
	"go.uber.org/zap"
)

type TeamService struct {
	teamRepo repository.TeamRepository
	userRepo repository.UserRepository
	logger   *zap.Logger
}

func NewTeamService(
	teamRepo repository.TeamRepository,
	userRepo repository.UserRepository,
	logger *zap.Logger,
) *TeamService {
	return &TeamService{
		teamRepo: teamRepo,
		userRepo: userRepo,
		logger:   logger,
	}
}

func (s *TeamService) Create(ctx context.Context, team domain.Team) (*domain.Team, error) {
	exists, err := s.teamRepo.Exists(ctx, team.TeamName)
	if err != nil {
		s.logger.Error("failed to check team existence", zap.Error(err))
		return nil, err
	}

	if exists {
		return nil, domain.NewDomainError(domain.ErrCodeTeamExists, domain.ErrTeamExists)
	}

	if err := s.teamRepo.Create(ctx, team); err != nil {
		s.logger.Error("failed to create team", zap.Error(err))
	}

	s.logger.Info("team successfully created", zap.String("team_name", team.TeamName))

	return &team, nil
}

func (s *TeamService) Get(ctx context.Context, teamName string) (*domain.Team, error) {
	team, err := s.teamRepo.GetByName(ctx, teamName)
	if err != nil {
		s.logger.Error("failed to get team", zap.Error(err))
		return nil, domain.NewDomainError(domain.ErrCodeNotFound, domain.ErrNotFound)
	}

	return team, nil
}
