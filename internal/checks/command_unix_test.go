//go:build linux

package checks

import (
	"Hard/internal/models"
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestCommand_Echo(t *testing.T) {
	fmt.Println("-------------------TEST COMMAND UNIX-------------------")
	out, err := Command(context.Background(), models.CheckConfig{
		Target: "echo hello",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "hello" {
		t.Errorf("expected 'hello', got %q", out)
	}
}

func TestCommand_TrimSpace(t *testing.T) {
	// echo añade \n. TrimSpace debe quitarlo.
	out, _ := Command(context.Background(), models.CheckConfig{
		Target: "printf '  spaced  \\n'",
	})
	if out != "spaced" {
		t.Errorf("expected 'spaced' (trimmed), got %q", out)
	}
}

func TestCommand_NonZeroExit(t *testing.T) {
	out, err := Command(context.Background(), models.CheckConfig{
		Target: "exit 3",
	})
	if err == nil {
		t.Fatal("expected error for exit 3, got nil")
	}
	if out != "" {
		t.Errorf("expected empty output, got %q", out)
	}
	if !strings.Contains(err.Error(), "exit status 3") {
		t.Errorf("expected 'exit status 3' in error, got %q", err.Error())
	}
}

func TestCommand_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancelado antes de ejecutar

	_, err := Command(ctx, models.CheckConfig{
		Target: "sleep 10",
	})
	if err == nil {
		t.Fatal("expected context.Canceled error, got nil")
	}
}
