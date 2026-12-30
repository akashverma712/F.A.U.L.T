package fault

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type RecoveryStore struct {
	db *sql.DB
}

func NewRecoveryStore(db *sql.DB) *RecoveryStore {
	return &RecoveryStore{db: db}
}

func (s *RecoveryStore) Create(
	ctx context.Context,
	recovery Recovery,
) error {
	if s.db == nil {
		return errors.New("database connection is nil")
	}

	if recovery.ID == uuid.Nil ||
		recovery.ExperimentID == uuid.Nil ||
		recovery.Target == "" {
		return errors.New("invalid recovery record")
	}

	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO recovery_operations (
			id,
			experiment_id,
			target,
			status,
			error_message,
			started_at,
			completed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		recovery.ID,
		recovery.ExperimentID,
		recovery.Target,
		recovery.Status,
		nullableString(recovery.Error),
		nullableTime(recovery.StartedAt),
		nullableTime(recovery.CompletedAt),
	)

	if err != nil {
		return fmt.Errorf("create recovery record: %w", err)
	}

	return nil
}

func (s *RecoveryStore) Update(
	ctx context.Context,
	recovery Recovery,
) error {
	if s.db == nil {
		return errors.New("database connection is nil")
	}

	if recovery.ID == uuid.Nil {
		return errors.New("invalid recovery ID")
	}

	result, err := s.db.ExecContext(
		ctx,
		`UPDATE recovery_operations
		SET status = $2,
			error_message = $3,
			started_at = $4,
			completed_at = $5,
			updated_at = NOW()
		WHERE id = $1`,
		recovery.ID,
		recovery.Status,
		nullableString(recovery.Error),
		nullableTime(recovery.StartedAt),
		nullableTime(recovery.CompletedAt),
	)

	if err != nil {
		return fmt.Errorf("update recovery record: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check recovery update: %w", err)
	}

	if rows == 0 {
		return ErrRecoveryNotFound
	}

	return nil
}

func (s *RecoveryStore) Get(
	ctx context.Context,
	id uuid.UUID,
) (Recovery, error) {
	if s.db == nil {
		return Recovery{}, errors.New("database connection is nil")
	}

	var recovery Recovery
	var errorMessage sql.NullString
	var startedAt sql.NullTime
	var completedAt sql.NullTime

	err := s.db.QueryRowContext(
		ctx,
		`SELECT
			id,
			experiment_id,
			target,
			status,
			error_message,
			started_at,
			completed_at
		FROM recovery_operations
		WHERE id = $1`,
		id,
	).Scan(
		&recovery.ID,
		&recovery.ExperimentID,
		&recovery.Target,
		&recovery.Status,
		&errorMessage,
		&startedAt,
		&completedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Recovery{}, ErrRecoveryNotFound
	}

	if err != nil {
		return Recovery{}, fmt.Errorf("get recovery record: %w", err)
	}

	if errorMessage.Valid {
		recovery.Error = errorMessage.String
	}

	if startedAt.Valid {
		recovery.StartedAt = startedAt.Time
	}

	if completedAt.Valid {
		recovery.CompletedAt = completedAt.Time
	}

	return recovery, nil
}

func (s *RecoveryStore) ListByExperiment(
	ctx context.Context,
	experimentID uuid.UUID,
) ([]Recovery, error) {
	if s.db == nil {
		return nil, errors.New("database connection is nil")
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT
			id,
			experiment_id,
			target,
			status,
			error_message,
			started_at,
			completed_at
		FROM recovery_operations
		WHERE experiment_id = $1
		ORDER BY created_at DESC`,
		experimentID,
	)

	if err != nil {
		return nil, fmt.Errorf("list recovery records: %w", err)
	}
	defer rows.Close()

	result := make([]Recovery, 0)

	for rows.Next() {
		var recovery Recovery
		var errorMessage sql.NullString
		var startedAt sql.NullTime
		var completedAt sql.NullTime

		if err := rows.Scan(
			&recovery.ID,
			&recovery.ExperimentID,
			&recovery.Target,
			&recovery.Status,
			&errorMessage,
			&startedAt,
			&completedAt,
		); err != nil {
			return nil, fmt.Errorf("scan recovery record: %w", err)
		}

		if errorMessage.Valid {
			recovery.Error = errorMessage.String
		}

		if startedAt.Valid {
			recovery.StartedAt = startedAt.Time
		}

		if completedAt.Valid {
			recovery.CompletedAt = completedAt.Time
		}

		result = append(result, recovery)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recovery records: %w", err)
	}

	return result, nil
}

func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

func nullableTime(value interface{}) interface{} {
	if t, ok := value.(interface{ IsZero() bool }); ok && t.IsZero() {
		return nil
	}
	return value
}
