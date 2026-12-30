package remote

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidTarget = errors.New("invalid ansible target")
	ErrRunnerConfig  = errors.New("invalid ansible runner configuration")
)

type AnsibleRunner struct {
	Inventory string
	Playbook  string
	Binary    string
	Timeout   time.Duration

	mu sync.RWMutex
}

type Result struct {
	Output      string        `json:"output"`
	Duration    time.Duration `json:"duration"`
	Target      string        `json:"target"`
	StartedAt   time.Time     `json:"started_at"`
	CompletedAt time.Time     `json:"completed_at"`
	ExitCode    int           `json:"exit_code"`
	Successful  bool          `json:"successful"`
}

func (a *AnsibleRunner) Execute(
	ctx context.Context,
	target string,
) (*Result, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	target = strings.TrimSpace(target)

	if target == "" ||
		strings.HasPrefix(target, "-") ||
		strings.ContainsAny(target, "\r\n\x00") {
		return nil, ErrInvalidTarget
	}

	a.mu.RLock()

	inventory := strings.TrimSpace(a.Inventory)
	playbook := strings.TrimSpace(a.Playbook)
	binary := strings.TrimSpace(a.Binary)
	timeout := a.Timeout

	a.mu.RUnlock()

	if inventory == "" || playbook == "" {
		return nil, ErrRunnerConfig
	}

	if binary == "" {
		binary = "ansible-playbook"
	}

	if timeout <= 0 {
		timeout = 5 * time.Minute
	}

	executionCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	startedAt := time.Now().UTC()

	cmd := exec.CommandContext(
		executionCtx,
		binary,
		"-i",
		inventory,
		playbook,
		"--limit",
		target,
	)

	output, executionErr := cmd.CombinedOutput()

	completedAt := time.Now().UTC()

	result := &Result{
		Output:      string(output),
		Duration:    completedAt.Sub(startedAt),
		Target:      target,
		StartedAt:   startedAt,
		CompletedAt: completedAt,
		ExitCode:    0,
		Successful:  executionErr == nil,
	}

	if executionErr != nil {
		result.ExitCode = -1

		if cmd.ProcessState != nil {
			result.ExitCode = cmd.ProcessState.ExitCode()
		}

		if executionCtx.Err() != nil {
			return result, fmt.Errorf(
				"ansible execution interrupted: %w",
				executionCtx.Err(),
			)
		}

		return result, fmt.Errorf(
			"ansible execution failed: %w",
			executionErr,
		)
	}

	return result, nil
}
