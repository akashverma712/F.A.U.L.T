
package experiment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("experiment not found")
	ErrConflict = errors.New("invalid experiment status transition")
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(
	ctx context.Context,
	req CreateExperimentRequest,
) (Experiment, error) {
	now := time.Now().UTC()

	exp := Experiment{
		ID:          uuid.NewString(),
		Name:        req.Name,
		Description: req.Description,
		Target:      req.Target,
		FaultType:   req.FaultType,
		Duration:    req.Duration,
		Status:      StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	query := `
		INSERT INTO experiments (
			id, name, description, target,
			fault_type, duration_seconds,
			status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		exp.ID,
		exp.Name,
		exp.Description,
		exp.Target,
		exp.FaultType,
		exp.Duration,
		exp.Status,
		exp.CreatedAt,
		exp.UpdatedAt,
	)

	if err != nil {
		return Experiment{}, fmt.Errorf("create experiment: %w", err)
	}

	return exp, nil
}

func (s *Store) List(ctx context.Context) ([]Experiment, error) {
	query := `
		SELECT id, name, description, target,
		       fault_type, duration_seconds, status,
		       created_at, updated_at
		FROM experiments
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list experiments: %w", err)
	}
	defer rows.Close()

	result := make([]Experiment, 0)

	for rows.Next() {
		var exp Experiment

		err := rows.Scan(
			&exp.ID,
			&exp.Name,
			&exp.Description,
			&exp.Target,
			&exp.FaultType,
			&exp.Duration,
			&exp.Status,
			&exp.CreatedAt,
			&exp.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan experiment: %w", err)
		}

		result = append(result, exp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate experiments: %w", err)
	}

	return result, nil
}

func (s *Store) Get(
	ctx context.Context,
	id string,
) (Experiment, error) {
	var exp Experiment

	query := `
		SELECT id, name, description, target,
		       fault_type, duration_seconds, status,
		       created_at, updated_at
		FROM experiments
		WHERE id = $1
	`

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&exp.ID,
		&exp.Name,
		&exp.Description,
		&exp.Target,
		&exp.FaultType,
		&exp.Duration,
		&exp.Status,
		&exp.CreatedAt,
		&exp.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Experiment{}, ErrNotFound
	}

	if err != nil {
		return Experiment{}, fmt.Errorf("get experiment: %w", err)
	}

	return exp, nil
}

func (s *Store) UpdateStatus(
	ctx context.Context,
	id string,
	status Status,
) (Experiment, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Experiment{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var exp Experiment

	err = tx.QueryRowContext(ctx, `
		SELECT id, name, description, target,
		       fault_type, duration_seconds, status,
		       created_at, updated_at
		FROM experiments
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(
		&exp.ID,
		&exp.Name,
		&exp.Description,
		&exp.Target,
		&exp.FaultType,
		&exp.Duration,
		&exp.Status,
		&exp.CreatedAt,
		&exp.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Experiment{}, ErrNotFound
	}

	if err != nil {
		return Experiment{}, fmt.Errorf("read experiment: %w", err)
	}

	if !validTransition(exp.Status, status) {
		return Experiment{}, ErrConflict
	}

	exp.Status = status
	exp.UpdatedAt = time.Now().UTC()

	_, err = tx.ExecContext(ctx, `
		UPDATE experiments
		SET status = $1, updated_at = $2
		WHERE id = $3
	`, exp.Status, exp.UpdatedAt, exp.ID)

	if err != nil {
		return Experiment{}, fmt.Errorf("update experiment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Experiment{}, fmt.Errorf("commit transaction: %w", err)
	}

	return exp, nil
}

func validTransition(current, next Status) bool {
	switch current {
	case StatusPending:
		return next == StatusRunning || next == StatusCancelled

	case StatusRunning:
		return next == StatusCompleted ||
			next == StatusFailed ||
			next == StatusCancelled

	default:
		return false
	}
}
