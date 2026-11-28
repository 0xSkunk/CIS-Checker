//go:build windows

package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"Hard/internal/models"
)

// File lee el contenido de un archivo en Windows.
//
// Limitación conocida: "permissions" no está soportado en Windows
// (Windows usa ACLs, no permisos POSIX octales). Devuelve error si se usa.
func File(ctx context.Context, c models.CheckConfig) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if c.Operator == "permissions" {
		return "", errors.New("file permissions check is not supported on Windows (uses ACLs, not POSIX octal)")
	}

	data, err := os.ReadFile(c.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%w: file %q", ErrValueNotFound, c.Path)
		}
		return "", fmt.Errorf("read %q: %w", c.Path, err)
	}
	return strings.TrimSpace(string(data)), nil
}
