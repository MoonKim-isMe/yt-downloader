package process

import (
	"context"
	"os/exec"
)

// CommandContext runs a tool directly without a visible console on Windows.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	configure(cmd)
	return cmd
}
