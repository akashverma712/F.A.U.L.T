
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
	ExitCode  int    `json:"exit_code"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	Duration  string `json:"duration"`
	Success   bool   `json:"success"`
}

func Execute(ctx context.Context, req Request) (*Result, error) {
	if req.Command == "" {
		return nil, fmt.Errorf("command is required")
	}

	if req.Timeout <= 0 {
		req.Timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()

	start := time.Now()

	cmd := exec.CommandContext(ctx, req.Command, req.Args...)

	stdout, err := cmd.Output()

	result := &Result{
		Stdout:   string(stdout),
		Duration: time.Since(start).String(),
		Success:  err == nil,
		ExitCode: 0,
	}

	if err != nil {
		result.Success = false

		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
			result.Stderr = string(exitErr.Stderr)
		} else {
			result.Stderr = err.Error()
		}

		if ctx.Err() != nil {
			return result, ctx.Err()
		}
	}

	return result, nil
}
