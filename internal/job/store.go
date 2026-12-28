
package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrNoJobsAvailable = errors.New("no jobs available")

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, req CreateRequest) (*Job, error) {
	if len(req.Payload) == 0 {
		req.Payload = json.RawMessage(`{}`)
	}

	var j Job
	var result []byte

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO jobs (experiment_id, job_type, payload)
		VALUES ($1, $2, $3)
		RETURNING id, experiment_id, agent_id, job_type,
		          payload, status, result, created_at,
		          assigned_at, started_at, completed_at
	`,
		req.ExperimentID,
		req.JobType,
		req.Payload,
	).Scan(
		&j.ID,
		&j.ExperimentID,
		&j.AgentID,
		&j.JobType,
		&j.Payload,
		&j.Status,
		&result,
		&j.CreatedAt,
		&j.AssignedAt,
		&j.StartedAt,
		&j.CompletedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}

	j.Result = json.RawMessage(result)

	return &j, nil
}

func (s *Store) List(ctx context.Context) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, experiment_id, agent_id, job_type,
		       payload, status, result, created_at,
		       assigned_at, started_at, completed_at
		FROM jobs
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []Job

	for rows.Next() {
		var j Job
		var result []byte

		err := rows.Scan(
			&j.ID,
			&j.ExperimentID,
			&j.AgentID,
			&j.JobType,
			&j.Payload,
			&j.Status,
			&result,
			&j.CreatedAt,
			&j.AssignedAt,
			&j.StartedAt,
			&j.CompletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}

		j.Result = json.RawMessage(result)

		jobs = append(jobs, j)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobs, nil
}

func (s *Store) Claim(ctx context.Context, agentID uuid.UUID) (*Job, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var agentStatus string

	err = tx.QueryRowContext(ctx, `
		SELECT status FROM agents WHERE id = $1
	`, agentID).Scan(&agentStatus)

	if err != nil {
		return nil, fmt.Errorf("find agent: %w", err)
	}

	if agentStatus != "online" {
		return nil, errors.New("agent is not online")
	}

	var j Job
	var result []byte

	err = tx.QueryRowContext(ctx, `
		WITH next_job AS (
			SELECT id
			FROM jobs
			WHERE status = 'queued'
			ORDER BY created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE jobs
		SET agent_id = $1,
		    status = 'assigned',
		    assigned_at = NOW()
		WHERE id = (SELECT id FROM next_job)
		RETURNING id, experiment_id, agent_id, job_type,
		          payload, status, result, created_at,
		          assigned_at, started_at, completed_at
	`, agentID).Scan(
		&j.ID,
		&j.ExperimentID,
		&j.AgentID,
		&j.JobType,
		&j.Payload,
		&j.Status,
		&result,
		&j.CreatedAt,
		&j.AssignedAt,
		&j.StartedAt,
		&j.CompletedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoJobsAvailable
	}

	if err != nil {
		return nil, fmt.Errorf("claim job: %w", err)
	}

	j.Result = json.RawMessage(result)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &j, nil
}

func (s *Store) Start(
	ctx context.Context,
	jobID uuid.UUID,
	agentID uuid.UUID,
) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE jobs
		SET status = 'running',
		    started_at = NOW()
		WHERE id = $1
		  AND agent_id = $2
		  AND status = 'assigned'
	`, jobID, agentID)

	if err != nil {
		return fmt.Errorf("start job: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("job not found, not assigned to this agent, or already started")
	}

	return nil
}

func (s *Store) Complete(
	ctx context.Context,
	jobID uuid.UUID,
	agentID uuid.UUID,
	result json.RawMessage,
) error {
	if len(result) == 0 {
		result = json.RawMessage(`{}`)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE jobs
		SET status = 'completed',
		    result = $1,
		    completed_at = NOW()
		WHERE id = $2
		  AND agent_id = $3
		  AND status = 'running'
	`, result, jobID, agentID)

	if err != nil {
		return fmt.Errorf("complete job: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("job not found, not running, or not assigned to this agent")
	}

	return nil
}

func (s *Store) Fail(
	ctx context.Context,
	jobID uuid.UUID,
	agentID uuid.UUID,
	result json.RawMessage,
) error {
	if len(result) == 0 {
		result = json.RawMessage(`{}`)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE jobs
		SET status = 'failed',
		    result = $1,
		    completed_at = NOW()
		WHERE id = $2
		  AND agent_id = $3
		  AND status = 'running'
	`, result, jobID, agentID)

	if err != nil {
		return fmt.Errorf("fail job: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("job not found, not running, or not assigned to this agent")
	}

	return nil
}
