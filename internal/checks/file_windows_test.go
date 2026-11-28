//go:build windows

package checks

import (
	"Hard/internal/models"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFile_ReadContent(t *testing.T) {
	fmt.Println("-------------------TEST FILE WINDOWS-------------------")
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("hello world\r\n"), 0644); err != nil {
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
		Path:     "C:\\NonExistent\\Path\\File.txt",
		Operator: "contains",
	})
	if !errors.Is(err, ErrValueNotFound) {
		t.Errorf("expected ErrValueNotFound, got %v", err)
	}
}

func TestFile_PermissionsNotSupportedOnWindows(t *testing.T) {
	// En Windows, "permissions" debe devolver ERROR claro (ACLs, no POSIX).
	// No es FAIL: no es que el sistema no cumpla, es que el check no aplica.
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := File(context.Background(), models.CheckConfig{
		Path:     path,
		Operator: "permissions",
	})
	if err == nil {
		t.Fatal("expected error for 'permissions' on Windows, got nil")
	}
	if !strings.Contains(err.Error(), "not supported on Windows") {
		t.Errorf("expected error mentioning 'not supported on Windows', got %q", err.Error())
	}
	// Importante: NO debe ser ErrValueNotFound, porque eso se convertiría en FAIL.
	if errors.Is(err, ErrValueNotFound) {
		t.Error("permissions error must NOT be ErrValueNotFound (would become FAIL, not ERROR)")
	}
}

func TestFile_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := File(ctx, models.CheckConfig{
		Path:     path,
		Operator: "contains",
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}
