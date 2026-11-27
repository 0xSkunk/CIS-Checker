// registry_stub.go
//go:build !windows

package checks

import (
	"context"
	"errors"

	"Hard/internal/models"
)

func Registry(ctx context.Context, c models.CheckConfig) (string, error) {
	return "", errors.New("registry check is not supported on this OS")
}
