package process

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestCommandContextCapturesOutput(t *testing.T) {
	out, err := CommandContext(context.Background(), os.Args[0], "-test.run=^$").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "PASS") {
		t.Fatalf("test subprocess: %v, %s", err, out)
	}
}

func TestCommandContextHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := CommandContext(ctx, os.Args[0]).Run(); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
