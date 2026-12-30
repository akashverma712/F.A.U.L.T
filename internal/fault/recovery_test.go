
package fault

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func waitForRecovery(
	t *testing.T,
	manager *RecoveryManager,
	id uuid.UUID,
	expected RecoveryStatus,
) Recovery {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		recovery, err := manager.Get(id)
		if err != nil {
			t.Fatal(err)
		}

		if recovery.Status == expected {
			return recovery
		}

		time.Sleep(10 * time.Millisecond)
	}

	recovery, _ := manager.Get(id)
	t.Fatalf(
		"expected status %q, got %q",
		expected,
		recovery.Status,
	)

	return Recovery{}
}

func TestRecoveryStartSuccess(t *testing.T) {
	manager := NewRecoveryManager()
	experimentID := uuid.New()

	recovery, err := manager.Start(
		context.Background(),
		experimentID,
		"server-01",
		func(ctx context.Context, r Recovery) error {
			return nil
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if recovery.Status != RecoveryPending {
		t.Fatalf("expected pending, got %s", recovery.Status)
	}

	result := waitForRecovery(
		t,
		manager,
		recovery.ID,
		RecoveryCompleted,
	)

	if result.ExperimentID != experimentID {
		t.Fatal("experiment ID mismatch")
	}

	if result.Target != "server-01" {
		t.Fatal("target mismatch")
	}

	if result.StartedAt.IsZero() {
		t.Fatal("started_at was not recorded")
	}

	if result.CompletedAt.IsZero() {
		t.Fatal("completed_at was not recorded")
	}
}

func TestRecoveryStartFailure(t *testing.T) {
	manager := NewRecoveryManager()
	expectedErr := errors.New("cleanup failed")

	recovery, err := manager.Start(
		context.Background(),
		uuid.New(),
		"server-02",
		func(ctx context.Context, r Recovery) error {
			return expectedErr
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result := waitForRecovery(
		t,
		manager,
		recovery.ID,
		RecoveryFailed,
	)

	if result.Error != expectedErr.Error() {
		t.Fatalf("unexpected error: %s", result.Error)
	}
}

func TestRecoveryCancel(t *testing.T) {
	manager := NewRecoveryManager()

	recovery, err := manager.Start(
		context.Background(),
		uuid.New(),
		"server-03",
		func(ctx context.Context, r Recovery) error {
			<-ctx.Done()
			return ctx.Err()
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	waitForRecovery(
		t,
		manager,
		recovery.ID,
		RecoveryRunning,
	)

	if err := manager.Cancel(recovery.ID); err != nil {
		t.Fatal(err)
	}

	result := waitForRecovery(
		t,
		manager,
		recovery.ID,
		RecoveryFailed,
	)

	if result.CompletedAt.IsZero() {
		t.Fatal("cancellation completion time missing")
	}
}

func TestRecoveryInvalidRequest(t *testing.T) {
	manager := NewRecoveryManager()

	tests := []struct {
		name         string
		experimentID uuid.UUID
		target       string
		recover      RecoveryFunc
	}{
		{
			name:         "missing experiment ID",
			experimentID: uuid.Nil,
			target:       "server",
			recover:      func(context.Context, Recovery) error { return nil },
		},
		{
			name:         "missing target",
			experimentID: uuid.New(),
			target:       "",
			recover:      func(context.Context, Recovery) error { return nil },
		},
		{
			name:         "missing recovery function",
			experimentID: uuid.New(),
			target:       "server",
			recover:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := manager.Start(
				context.Background(),
				tt.experimentID,
				tt.target,
				tt.recover,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestRecoveryGetNotFound(t *testing.T) {
	manager := NewRecoveryManager()

	_, err := manager.Get(uuid.New())

	if !errors.Is(err, ErrRecoveryNotFound) {
		t.Fatalf("expected ErrRecoveryNotFound, got %v", err)
	}
}

func TestRecoveryCancelNotRunning(t *testing.T) {
	manager := NewRecoveryManager()

	err := manager.Cancel(uuid.New())

	if !errors.Is(err, ErrRecoveryNotFound) {
		t.Fatalf("expected ErrRecoveryNotFound, got %v", err)
	}
}

func TestRecoveryList(t *testing.T) {
	manager := NewRecoveryManager()

	for i := 0; i < 3; i++ {
		_, err := manager.Start(
			context.Background(),
			uuid.New(),
			"server",
			func(ctx context.Context, r Recovery) error {
				return nil
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		all := manager.List()

		completed := 0
		for _, recovery := range all {
			if recovery.Status == RecoveryCompleted {
				completed++
			}
		}

		if completed == 3 {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("not all recovery operations completed")
}
