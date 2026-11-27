//go:build windows

package checks

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall"

	"Hard/internal/models"

	"golang.org/x/sys/windows/registry"
)

func Registry(ctx context.Context, c models.CheckConfig) (string, error) {
	// Cancelacion Ctrl + C
	if err := ctx.Err(); err != nil {
		return "", err
	}

	// Ruta de la clave. Acepta con o sin prefijo "HKLM\" por comodidad,
	keyPath := strings.TrimPrefix(c.Path, "HKLM\\")
	keyPath = strings.TrimPrefix(keyPath, "HKEY_LOCAL_MACHINE\\")

	// Abrir la clave en HKLM con permiso de solo lectura.
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, keyPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) { // Si no se encuentra devuelve error
			return "", fmt.Errorf("%w: key %q", ErrValueNotFound, keyPath)
		}
		return "", fmt.Errorf("open registry key %q: %w", keyPath, err)
	}
	defer key.Close() // Al terminar la funcion se cierra la key

	// Segunda comprobación de cancelación (abrir puede tardar en claves lentas).
	if err := ctx.Err(); err != nil {
		return "", err
	}

	// 5. Leer el valor y recoger su valor y el tipo de valor
	value, valType, err := key.GetIntegerValue(c.Target)
	if err != nil {
		if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
			return "", fmt.Errorf("%w: value %q in key %q", ErrValueNotFound, c.Target, keyPath)
		}
		return "", fmt.Errorf("read registry value %q in key %q: %w", c.Target, keyPath, err)
	}

	// Solo aceptamos tipos enteros. DWORD = 32 bits, QWORD = 64 bits.
	// GetIntegerValue devuelve uint64 en ambos casos; rechazamos strings, binarios, etc.
	if valType != registry.DWORD && valType != registry.QWORD {
		return "", fmt.Errorf(
			"registry value %q in key %q has unsupported type %d (only DWORD and QWORD are supported)",
			c.Target, keyPath, valType,
		)
	}

	// Convertimos el valor uint64 a valor decimal.
	return strconv.FormatUint(value, 10), nil
}
