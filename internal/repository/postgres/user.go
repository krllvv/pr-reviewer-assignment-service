package postgres

import (
	"avitotech-task-autumn2025/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateOrUpdate(ctx context.Context, user *domain.User) (*domain.User, error) {
	createQuery := `INSERT INTO users (user_id, username, team_id, is_active)
					VALUES ($1, $2, $3, $4)
					ON CONFLICT (user_id) DO UPDATE
					SET username = $2, team_id = $3, is_active = $4
					RETURNING user_id, username, team_id, is_active`
	var resUser domain.User

	err := r.db.QueryRowContext(ctx, createQuery, user.UserID, user.Username, user.TeamID, user.IsActive).
		Scan(&resUser.UserID, &resUser.Username, &resUser.TeamID, &resUser.IsActive)

	if err != nil {
		return nil, fmt.Errorf("failed to create/update user: %w", err)
	}

	return &resUser, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	getQuery := `SELECT user_id, username, team_id, is_active FROM users WHERE user_id = $1`
	var user domain.User

	err := r.db.QueryRowContext(ctx, getQuery, userID).Scan(&user.UserID, &user.Username, &user.TeamID, &user.IsActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) SetActive(ctx context.Context, userID uuid.UUID, isActive bool) error {
	updateQuery := `UPDATE users SET is_active = $1 WHERE user_id = $2`

	res, err := r.db.ExecContext(ctx, updateQuery, isActive, userID)
	if err != nil {
		return fmt.Errorf("failed to set user active status: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (r *UserRepository) GetUserReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error) {
	getPRsQuery := `SELECT pr.pr_id, pr.pr_name, pr.author_id, pr.status
					FROM pull_requests pr
					INNER JOIN pr_reviewers r ON pr.pr_id = r.pr_id
					WHERE r.user_id = $1`

	rows, err := r.db.QueryContext(ctx, getPRsQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user review PRs: %w", err)
	}
	defer rows.Close()

	var prs []domain.PullRequestShort
	for rows.Next() {
		var pr domain.PullRequestShort
		if err = rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, fmt.Errorf("failed to scan pr: %w", err)
		}
		prs = append(prs, pr)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate user review PRs: %w", err)
	}

	return prs, nil
}

func (r *UserRepository) GetActiveTeamMembers(ctx context.Context, teamID, excludeID uuid.UUID) ([]domain.User, error) {
	query := `SELECT user_id, username, team_id, is_active 
			  FROM users WHERE team_id = $1 AND is_active = true AND user_id != $2`

	rows, err := r.db.QueryContext(ctx, query, teamID, excludeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err = rows.Scan(&user.UserID, &user.Username, &user.TeamID, &user.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}

	return users, nil

}
