//go:build !windows

package checks

import (
	"Hard/internal/models"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestFile_ReadContent(t *testing.T) {
	fmt.Println("-------------------TEST FILE UNIX-------------------")

	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("hello world\n"), 0644); err != nil {
		t.Fatal(err)
	}

	out, err := File(context.Background(), models.CheckConfig{
		Path:     path,
		Operator: "contains",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "hello world" {
		t.Errorf("expected 'hello world' (trimmed), got %q", out)
	}
}

func TestFile_NotFound(t *testing.T) {
	_, err := File(context.Background(), models.CheckConfig{
		Path:     "/non/existent/path/file",
		Operator: "contains",
	})
	if !errors.Is(err, ErrValueNotFound) {
		t.Errorf("expected ErrValueNotFound, got %v", err)
	}
}

func TestFile_Permissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("x"), 0640); err != nil {
		t.Fatal(err)
	}

	out, err := File(context.Background(), models.CheckConfig{
		Path:     path,
		Operator: "permissions",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "0640" {
		t.Errorf("expected '0640', got %q", out)
	}
}

func TestFile_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := File(ctx, models.CheckConfig{
		Path:     "/etc/passwd",
		Operator: "contains",
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}
