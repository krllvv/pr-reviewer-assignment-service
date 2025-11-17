package postgres

import (
	"avitotech-task-autumn2025/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
)

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{
		db: db,
	}
}

func (r *TeamRepository) Create(ctx context.Context, team domain.Team) error {
	const (
		createTeamQuery  = `INSERT INTO teams (team_id, team_name) VALUES ($1, $2)`
		insertUsersQuery = `INSERT INTO users (user_id, username, team_id, is_active) VALUES ($1, $2, $3, $4)
							ON CONFLICT (user_id) DO UPDATE SET username = $2, team_id = $3, is_active = $4`
	)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	teamID := uuid.New()
	_, err = tx.ExecContext(ctx, createTeamQuery, teamID, team.TeamName)
	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	for _, member := range team.Members {
		_, err = tx.ExecContext(ctx, insertUsersQuery, member.UserID, member.Username, teamID, member.IsActive)
		if err != nil {
			return fmt.Errorf("failed to create/update users: %w", err)
		}
	}

	return tx.Commit()
}

func (r *TeamRepository) GetByName(ctx context.Context, teamName string) (*domain.Team, error) {
	const (
		getTeamQuery    = `SELECT team_id FROM teams WHERE team_name = $1`
		getMembersQuery = `SELECT user_id, username, is_active FROM users WHERE team_id = $1`
	)

	team := domain.Team{
		TeamName: teamName,
	}
	var teamID uuid.UUID

	err := r.db.QueryRowContext(ctx, getTeamQuery, teamName).Scan(&teamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("team not found")
		}
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, getMembersQuery, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var member domain.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan team member: %w", err)
		}
		team.Members = append(team.Members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate team members: %w", err)
	}

	return &team, nil
}

func (r *TeamRepository) Exists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	existsQuery := `SELECT EXISTS (SELECT 1 FROM teams WHERE team_name = $1)`
	err := r.db.QueryRowContext(ctx, existsQuery, teamName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check team existence: %w", err)
	}
	return exists, err
}
