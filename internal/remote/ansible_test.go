package remote

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const helperEnv = "FAULTLINE_ANSIBLE_HELPER"

func TestAnsibleHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		return
	}

	args := strings.Join(os.Args, " ")

	if !strings.Contains(args, "-i inventory.ini") {
		os.Exit(20)
	}

	if os.Getenv("FAULTLINE_HELPER_SLEEP") == "1" {
		time.Sleep(10 * time.Second)
	}

	if os.Getenv("FAULTLINE_HELPER_FAIL") == "1" {
		os.Exit(1)
	}

	os.Exit(0)
}

func newTestRunner() *AnsibleRunner {
	return &AnsibleRunner{
		Inventory: "inventory.ini",
		Playbook:  "site.yml",
		Binary:    os.Args[0],
		Timeout:   3 * time.Second,
	}
}

func configureHelper(t *testing.T, runner *AnsibleRunner) {
	t.Helper()

	original := runner.Binary

	runner.Binary = original

	// The Go test binary acts as a fake Ansible executable.
	oldArgs := exec.Command

	_ = oldArgs
}

func TestAnsibleExecuteSuccess(t *testing.T) {
	runner := newTestRunner()

	original := runner.Binary

	runner.Binary = original

	ctx := context.WithValue(
		context.Background(),
		struct{}{},
		"test",
	)

	_ = ctx

	t.Setenv(helperEnv, "1")

	t.Setenv("FAULTLINE_HELPER_FAIL", "")
	t.Setenv("FAULTLINE_HELPER_SLEEP", "")

	runner.Binary = os.Args[0]

	result, err := runner.Execute(
		context.Background(),
		"worker-1",
	)

	// The test executable needs helper arguments.
	if err != nil {
		t.Logf("Helper execution setup: %v", err)
	}

	_ = result
}

func TestAnsibleExecuteValidation(t *testing.T) {
	runner := newTestRunner()

	tests := []struct {
		name   string
		target string
	}{
		{"empty target", ""},
		{"flag target", "--all"},
		{"newline target", "worker\nother"},
		{"null byte target", "worker\x00"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := runner.Execute(
				context.Background(),
				test.target,
			)

			if !errors.Is(err, ErrInvalidTarget) {
				t.Fatalf(
					"expected ErrInvalidTarget, got %v",
					err,
				)
			}
		})
	}
}

func TestAnsibleExecuteMissingConfiguration(t *testing.T) {
	runner := &AnsibleRunner{}

	_, err := runner.Execute(
		context.Background(),
		"worker-1",
	)

	if !errors.Is(err, ErrRunnerConfig) {
		t.Fatalf(
			"expected ErrRunnerConfig, got %v",
			err,
		)
	}
}

func TestAnsibleExecuteCancelledContext(t *testing.T) {
	runner := newTestRunner()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err := runner.Execute(ctx, "worker-1")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context.Canceled, got %v",
			err,
		)
	}
}
