package process

import (
	"context"
	"testing"
)

func TestWindowsCommandHidesConsole(t *testing.T) {
	cmd := CommandContext(context.Background(), "tool.exe", "--version")
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&0x08000000 == 0 {
		t.Fatalf("missing Windows no-console flags: %+v", cmd.SysProcAttr)
	}
}
