package toolchain

import (
	"context"
	"testing"
)

func TestInspectMissingExecutable(t *testing.T) {
	got := inspect(context.Background(), t.TempDir(), "non-existent-yt-tool-unique-name", "--version")
	if got.Available {
		t.Fatalf("missing executable should be unavailable: %+v", got)
	}
}
