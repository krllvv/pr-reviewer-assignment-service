package postgres

import (
	"avitotech-task-autumn2025/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
)

type PullRequestRepository struct {
	db *sql.DB
}

func NewPullRequestRepository(db *sql.DB) *PullRequestRepository {
	return &PullRequestRepository{
		db: db,
	}
}

func (r *PullRequestRepository) Create(ctx context.Context, pr *domain.PullRequest) error {
	const (
		createQuery = `INSERT INTO pull_requests (pr_id, pr_name, author_id, status, need_more_reviewers, created_at)
					   VALUES  ($1, $2, $3, $4, $5, $6)`
		insertReviewersPRQuery = `INSERT INTO pr_reviewers (pr_id, user_id)
								  VALUES ($1, $2)`
	)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, createQuery, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status, pr.NeedMoreReviewers, pr.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create pull request: %w", err)
	}

	if len(pr.AssignedReviewersIDs) > 0 {
		for _, reviewerID := range pr.AssignedReviewersIDs {
			_, err = tx.ExecContext(ctx, insertReviewersPRQuery, pr.PullRequestID, reviewerID)
		}
		if err != nil {
			return fmt.Errorf("failed to add reviewers to pr: %w", err)
		}
	}

	return tx.Commit()
}

func (r *PullRequestRepository) GetByID(ctx context.Context, prID uuid.UUID) (*domain.PullRequest, error) {
	const (
		selectPRQuery = `SELECT pr_id, pr_name, author_id, status, need_more_reviewers, created_at, merged_at
						 FROM pull_requests WHERE pr_id = $1`
		selectReviewersQuery = `SELECT user_id
								FROM pr_reviewers WHERE pr_id = $1`
	)

	var pr domain.PullRequest
	var mergedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, selectPRQuery, prID).
		Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.NeedMoreReviewers, &pr.CreatedAt, &mergedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("pull request not found")
		}
		return nil, fmt.Errorf("failed to get pull request: %w", err)
	}

	if mergedAt.Valid {
		pr.MergedAt = mergedAt.Time
	}

	rows, err := r.db.QueryContext(ctx, selectReviewersQuery, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userID uuid.UUID
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		pr.AssignedReviewersIDs = append(pr.AssignedReviewersIDs, userID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate reviewers: %w", err)
	}

	return &pr, nil
}

func (r *PullRequestRepository) Update(ctx context.Context, pr *domain.PullRequest) error {
	const (
		updateQuery          = `UPDATE pull_requests SET status = $1, merged_at = $2 WHERE pr_id = $3`
		deleteReviewersQuery = `DELETE FROM pr_reviewers WHERE pr_id = $1`
		insertReviewersQuery = `INSERT INTO pr_reviewers (pr_id, user_id) VALUES ($1, $2)`
	)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, updateQuery, pr.Status, pr.MergedAt, pr.PullRequestID)
	if err != nil {
		return fmt.Errorf("failed to update pull request: %w", err)
	}

	_, err = tx.ExecContext(ctx, deleteReviewersQuery, pr.PullRequestID)
	if err != nil {
		return fmt.Errorf("failed to delete old reviewers from pr: %w", err)
	}

	for _, reviewerID := range pr.AssignedReviewersIDs {
		_, err = tx.ExecContext(ctx, insertReviewersQuery, pr.PullRequestID, reviewerID)
		if err != nil {
			return fmt.Errorf("failed to assign new reviewers to pr: %w", err)
		}
	}

	return tx.Commit()
}

func (r *PullRequestRepository) Exists(ctx context.Context, prID uuid.UUID) (bool, error) {
	var exists bool
	existsQuery := `SELECT EXISTS (SELECT 1 FROM pull_requests WHERE pr_id = $1)`
	err := r.db.QueryRowContext(ctx, existsQuery, prID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check pr existence: %w", err)
	}
	return exists, err
}
