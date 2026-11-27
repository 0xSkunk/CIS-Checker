package checks

import "errors"

// ErrValueNotFound indica que la clave o el valor solicitado no existe.
//
// Es distinto de un error real de lectura (permiso denegado, tipo no soportado,
// fallo del sistema). El check lo envuelve con %w; el evaluador lo detecta con
// errors.Is(execErr, checks.ErrValueNotFound) y decide el veredicto:
//   - FAIL por defecto (la regla esperaba que el valor existiera).
//   - PASS si en el futuro el YAML declara absent_is_compliant.
var ErrValueNotFound = errors.New("registry value not found")
