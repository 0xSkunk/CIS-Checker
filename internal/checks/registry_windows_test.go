//go:build windows

package checks

import (
	"Hard/internal/models"
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestRegistry_NotFound(t *testing.T) {
	fmt.Println("-------------------TEST REGISTRY WINDOWS-------------------")

	_, err := Registry(context.Background(), models.CheckConfig{
		Path:   "SOFTWARE\\NonExistent\\Fake\\ForTest",
		Target: "FakeValue",
	})
	if !errors.Is(err, ErrValueNotFound) {
		t.Errorf("expected ErrValueNotFound, got %v", err)
	}
}

func TestRegistry_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Registry(ctx, models.CheckConfig{
		Path:   "SOFTWARE",
		Target: "Anything",
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}
