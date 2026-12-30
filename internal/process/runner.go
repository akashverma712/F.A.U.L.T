package process

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

type Request struct {
	Command string        `json:"command"`
	Args    []string      `json:"args"`
	Timeout time.Duration `json:"timeout"`
}

type Result struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	Duration string `json:"duration"`
	Success  bool   `json:"success"`
}

func Execute(ctx context.Context, req Request) (*Result, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}

	if req.Command == "" {
		return nil, fmt.Errorf("command is required")
	}

	if req.Timeout <= 0 {
		req.Timeout = 30 * time.Second
	}

	executionCtx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()

	start := time.Now()

	cmd := exec.CommandContext(
		executionCtx,
		req.Command,
		req.Args...,
	)

	output, err := cmd.CombinedOutput()

	result := &Result{
		Duration: time.Since(start).String(),
		Success:  err == nil,
	}

	if err != nil {
		result.Success = false

		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
			result.Stderr = string(exitErr.Stderr)
		} else {
			result.Stderr = err.Error()
		}

		if executionCtx.Err() != nil {
			result.Stderr = string(output)
			return result, executionCtx.Err()
		}

		return result, nil
	}

	result.Stdout = string(output)
	return result, nil
}
