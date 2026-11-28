//go:build windows

package checks

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"Hard/internal/models"
)

func Command(ctx context.Context, c models.CheckConfig) (string, error) {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-Command", c.Target)
	output, err := cmd.CombinedOutput()
	out := strings.TrimSpace(string(output))

	if err != nil {
		return out, fmt.Errorf("powershell: %w", err)
	}
	return out, nil
}
