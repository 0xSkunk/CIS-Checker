package checks

import (
	"context"
	"errors"

	"Hard/internal/models"
)

func Command(ctx context.Context, c models.CheckConfig) (string, error) {
	return "", errors.New("command check not implemented")
}
