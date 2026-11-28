//go:build !windows

package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"Hard/internal/models"
)

// File lee información de un archivo en Linux/macOS.
//
// El operador del YAML decide QUÉ se lee:
//   - "permissions" → permisos POSIX en octal ("0644", "0600").
//   - cualquier otro → contenido del archivo (trimmed).
//
// Devuelve checks.ErrValueNotFound si el archivo no existe,
// para que el evaluador pueda distinguir "no existe" de "no pude leer".
func File(ctx context.Context, c models.CheckConfig) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if c.Operator == "permissions" {
		info, err := os.Stat(c.Path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return "", fmt.Errorf("%w: file %q", ErrValueNotFound, c.Path)
			}
			return "", fmt.Errorf("stat %q: %w", c.Path, err)
		}
		// Perm() devuelve los 9 bits rwxrwxrwx. Para SUID/SGID/sticky,
		// habría que usar info.Mode() entero. Para el 99% de CIS, Perm() basta.
		return fmt.Sprintf("%04o", info.Mode().Perm()), nil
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
