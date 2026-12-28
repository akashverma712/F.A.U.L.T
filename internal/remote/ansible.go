
package remote

import (
    "context"
    "fmt"
    "os/exec"
    "strings"
    "time"
)

type AnsibleRunner struct {
    Inventory string
    Playbook  string
}

type Result struct {
    Output   string        `json:"output"`
    Duration time.Duration `json:"duration"`
}

func (a *AnsibleRunner) Execute(
    ctx context.Context,
    target string,
) (*Result, error) {

    if a.Inventory == "" || a.Playbook == "" {
        return nil, fmt.Errorf("inventory and playbook required")
    }

    if target == "" || strings.HasPrefix(target, "-") {
        return nil, fmt.Errorf("invalid target")
    }

    ctx, cancel := context.WithTimeout(
        ctx,
        5*time.Minute,
    )
    defer cancel()

    start := time.Now()

    cmd := exec.CommandContext(
        ctx,
        "ansible-playbook",
        "-i", a.Inventory,
        a.Playbook,
        "--limit", target,
    )

    output, err := cmd.CombinedOutput()

    result := &Result{
        Output:   string(output),
        Duration: time.Since(start),
    }

    if err != nil {
        return result, fmt.Errorf(
            "ansible execution failed: %w",
            err,
        )
    }

    return result, nil
}
