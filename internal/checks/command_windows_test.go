//go:build windows

package checks

import (
	"Hard/internal/models"
	"context"
	"fmt"
	"testing"
)

func TestCommand_Echo(t *testing.T) {
	fmt.Println("-------------------TEST COMMAND WINDOWS-------------------")
	out, err := Command(context.Background(), models.CheckConfig{
		Target: "Write-Output 'hello'",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "hello" {
		t.Errorf("expected 'hello', got %q", out)
	}
}

func TestCommand_NonZeroExit(t *testing.T) {
	_, err := Command(context.Background(), models.CheckConfig{
		Target: "exit 1",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCommand_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Command(ctx, models.CheckConfig{
		Target: "Start-Sleep -Seconds 60",
	})
	if err == nil {
		t.Fatal("expected error for cancelled ctx, got nil")
	}
}
