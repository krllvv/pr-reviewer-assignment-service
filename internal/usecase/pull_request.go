package usecase

import (
	"avitotech-task-autumn2025/internal/domain"
	"avitotech-task-autumn2025/internal/repository"
	"context"
	"fmt"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"math/rand"
	"time"
)

type PullRequestService struct {
	prRepo   repository.PullRequestRepository
	userRepo repository.UserRepository
	teamRepo repository.TeamRepository
	logger   *zap.Logger
}

func NewPullRequestService(
	prRepo repository.PullRequestRepository,
	userRepo repository.UserRepository,
	teamRepo repository.TeamRepository,
	logger *zap.Logger,
) *PullRequestService {
	return &PullRequestService{
		prRepo:   prRepo,
		userRepo: userRepo,
		teamRepo: teamRepo,
		logger:   logger,
	}
}

func (s *PullRequestService) Create(ctx context.Context, prID uuid.UUID, prName string, authorID uuid.UUID) (*domain.PullRequest, error) {
	exists, err := s.prRepo.Exists(ctx, prID)
	if err != nil {
		s.logger.Error("failed to check existence of pr", zap.Error(err))
		return nil, err
	}
	if exists {
		s.logger.Info("pr already exists", zap.String("prID", prID.String()))
		return nil, domain.NewDomainError(domain.ErrCodePRExists, domain.ErrPRExists)
	}

	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		s.logger.Error("failed to get author", zap.Error(err))
		return nil, domain.NewDomainError(domain.ErrCodeNotFound, domain.ErrNotFound)
	}

	reviewers, err := s.selectReviewers(ctx, author.TeamID, authorID, 2)
	if err != nil {
		s.logger.Error("failed to select reviewers", zap.Error(err))
		return nil, err
	}

	needMoreReviewers := len(reviewers) < 2

	pr := &domain.PullRequest{
		PullRequestID:        prID,
		PullRequestName:      prName,
		AuthorID:             authorID,
		Status:               domain.StatusOPEN,
		NeedMoreReviewers:    needMoreReviewers,
		AssignedReviewersIDs: reviewers,
		CreatedAt:            time.Now(),
	}

	if err := s.prRepo.Create(ctx, pr); err != nil {
		s.logger.Error("failed to create pr", zap.Error(err))
		return nil, err
	}

	s.logger.Info("created pr", zap.String("pr_id", prID.String()))

	return pr, nil
}

func (s *PullRequestService) Merge(ctx context.Context, prID uuid.UUID) (*domain.PullRequest, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		s.logger.Error("failed to get pr", zap.Error(err))
		return nil, domain.NewDomainError(domain.ErrCodeNotFound, domain.ErrNotFound)
	}

	if pr.Status == domain.StatusMERGED {
		s.logger.Info("pr already merged", zap.String("pr_id", prID.String()))
		return pr, nil
	}

	pr.Status = domain.StatusMERGED
	pr.MergedAt = time.Now()

	if err := s.prRepo.Update(ctx, pr); err != nil {
		s.logger.Error("failed to update pr", zap.Error(err))
		return nil, err
	}

	s.logger.Info("pr successfully merged", zap.String("pr_id", prID.String()))

	return pr, nil
}

func (s *PullRequestService) Reassign(ctx context.Context, prID, oldReviewerID uuid.UUID) (*domain.PullRequest, string, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		s.logger.Error("failed to get pr", zap.Error(err))
		return nil, "", domain.NewDomainError(domain.ErrCodeNotFound, domain.ErrNotFound)
	}

	if pr.Status == domain.StatusMERGED {
		return nil, "", domain.NewDomainError(domain.ErrCodePRMerged, domain.ErrPRMerged)
	}

	found := false
	for _, reviewerID := range pr.AssignedReviewersIDs {
		if reviewerID == oldReviewerID {
			found = true
			break
		}
	}

	if !found {
		s.logger.Warn("Reviewer was not assigned to pr",
			zap.String("pr_id", prID.String()),
			zap.String("reviewer_id", oldReviewerID.String()),
		)
		return nil, "", domain.NewDomainError(domain.ErrCodeNotAssigned, domain.ErrNotAssigned)
	}

	oldReviewer, err := s.userRepo.GetByID(ctx, oldReviewerID)
	if err != nil {
		s.logger.Error("failed to get old reviewer", zap.Error(err))
		return nil, "", domain.NewDomainError(domain.ErrCodeNotFound, domain.ErrNotFound)
	}

	candidates, err := s.userRepo.GetActiveTeamMembers(ctx, oldReviewer.TeamID, uuid.Nil)
	if err != nil {
		s.logger.Error("failed to get team members", zap.Error(err))
		return nil, "", fmt.Errorf("failed to get team members: %w", err)
	}

	availableCandidates := s.filterCandidates(candidates, pr.AssignedReviewersIDs, pr.AuthorID)
	if len(availableCandidates) == 0 {
		s.logger.Warn("no candidates to reassign", zap.String("pr_id", prID.String()))
		return nil, "", domain.NewDomainError(domain.ErrCodeNoCandidate, domain.ErrNoCandidate)
	}

	newReviewer := s.selectRandomCandidate(availableCandidates)

	for i, reviewerID := range pr.AssignedReviewersIDs {
		if reviewerID == oldReviewerID {
			pr.AssignedReviewersIDs[i] = newReviewer.UserID
			break
		}
	}

	pr.NeedMoreReviewers = len(pr.AssignedReviewersIDs) < 2

	if err := s.prRepo.Update(ctx, pr); err != nil {
		s.logger.Error("failed to update pr", zap.Error(err))
		return nil, "", fmt.Errorf("failed to update pr: %w", err)
	}

	s.logger.Info("reviewer reassigned successfully",
		zap.String("pr_id", prID.String()),
		zap.String("old_reviewer_id", oldReviewerID.String()),
		zap.String("new_reviewer_id", newReviewer.UserID.String()))

	return pr, newReviewer.UserID.String(), nil
}

func (s *PullRequestService) selectReviewers(ctx context.Context, teamID, authorID uuid.UUID, maxReviewersCount int) ([]uuid.UUID, error) {
	candidates, err := s.userRepo.GetActiveTeamMembers(ctx, teamID, authorID)
	if err != nil {
		s.logger.Error("failed to get active members", zap.Error(err))
		return nil, err
	}

	if len(candidates) == 0 {
		s.logger.Warn("no active reviewers found", zap.String("team_id", teamID.String()))
		return []uuid.UUID{}, nil
	}

	count := maxReviewersCount
	if len(candidates) < count {
		count = len(candidates)
	}

	s.shuffleUsers(candidates)

	reviewers := make([]uuid.UUID, count)
	for i := 0; i < count; i++ {
		reviewers[i] = candidates[i].UserID
	}

	return reviewers, nil
}

func (s *PullRequestService) filterCandidates(candidates []domain.User, reviewers []uuid.UUID, authorID uuid.UUID) []domain.User {
	filtered := make([]domain.User, 0, len(candidates))

	exclude := make(map[uuid.UUID]struct{}, len(reviewers)+1)
	exclude[authorID] = struct{}{}
	for _, reviewerID := range reviewers {
		exclude[reviewerID] = struct{}{}
	}

	for _, candidate := range candidates {
		if _, ok := exclude[candidate.UserID]; !ok {
			filtered = append(filtered, candidate)
		}
	}

	return filtered
}

func (s *PullRequestService) selectRandomCandidate(candidates []domain.User) *domain.User {
	if len(candidates) == 0 {
		return nil
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	idx := r.Intn(len(candidates))

	return &candidates[idx]
}

func (s *PullRequestService) shuffleUsers(users []domain.User) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := len(users) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		users[i], users[j] = users[j], users[i]
	}
}
