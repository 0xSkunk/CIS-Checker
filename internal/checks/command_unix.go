//go:build !windows

package checks

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"Hard/internal/models"
)

// Command ejecuta c.Target como comando de shell en Linux/macOS.
// Usa bash -c (Ubuntu/Debian tienen bash por defecto)
func Command(ctx context.Context, c models.CheckConfig) (string, error) {
	cmd := exec.CommandContext(ctx, "bash", "-c", c.Target)
	output, err := cmd.CombinedOutput()
	out := strings.TrimSpace(string(output))

	if err != nil {
		return out, fmt.Errorf("bash: %w", err)
	}
	return out, nil
}
