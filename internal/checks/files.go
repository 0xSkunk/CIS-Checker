package checks

import (
	"context"
	"errors"

	"Hard/internal/models"
)

func File(ctx context.Context, c models.CheckConfig) (string, error) {
	return "", errors.New("file check not implemented")
}
