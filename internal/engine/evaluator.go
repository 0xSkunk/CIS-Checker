package engine

import (
	"Hard/internal/checks"
	"Hard/internal/models"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func Evaluator(r models.Rule, raw string, execErr error) models.AuditResult {

	// Si no se encuentra el valor, pero por defecto esta activado devuelve un PASS. En contra si no se encuentra y no esta por defecto un FAIL.
	if errors.Is(execErr, checks.ErrValueNotFound) {
		if r.Check.AbsentIsCompliant {
			return models.AuditResult{
				Rule:   r,
				Status: models.StatusPass,
				Reason: "value not present; secure OS default applies",
			}
		}
		return models.AuditResult{
			Rule:         r,
			Status:       models.StatusFail,
			ActualOutput: raw,
			Reason:       fmt.Sprintf("value not found, expected %s", r.Check.Expected),
		}
	}

	// Si da algun error
	if execErr != nil {
		return models.AuditResult{Rule: r, Status: models.StatusError, ActualOutput: raw, Reason: execErr.Error()}
	}

	// Si el valor a comprobar esta vacio se devuelve un error
	if r.Check.Expected == "" {
		return models.AuditResult{
			Rule:   r,
			Status: models.StatusError,
			Reason: "empty expected value in rule config",
		}
	}

	switch r.Check.Operator { // Creamos un switch para cada tipo de operador
	case "equals":
		if raw == r.Check.Expected { // Si el resultado es el mismo que el esperado devuelve PASS
			return models.AuditResult{Rule: r, Status: models.StatusPass, ActualOutput: raw, Reason: ""}
		}
		return models.AuditResult{Rule: r, Status: models.StatusFail, ActualOutput: raw, Reason: fmt.Sprintf("value %q != expected %q", raw, r.Check.Expected)}

	case "contains": // Creamos resultados para contains
		if strings.Contains(raw, r.Check.Expected) {
			return models.AuditResult{Rule: r, Status: models.StatusPass, ActualOutput: raw, Reason: ""}
		}
		return models.AuditResult{Rule: r, Status: models.StatusFail, ActualOutput: raw, Reason: fmt.Sprintf("value %q does not contain %q", raw, r.Check.Expected)}

	case "regex": // Resultados para regex
		exp, err := regexp.MatchString(r.Check.Expected, raw)
		if err != nil { // En caso de que la regex sea invalida
			return models.AuditResult{Rule: r, Status: models.StatusError, ActualOutput: raw, Reason: "invalid regex: " + err.Error()}
		}
		if exp {
			return models.AuditResult{Rule: r, Status: models.StatusPass, ActualOutput: raw, Reason: ""}
		}
		return models.AuditResult{Rule: r, Status: models.StatusFail, ActualOutput: raw, Reason: fmt.Sprintf("value %q does not match pattern %q", raw, r.Check.Expected)}

	case "permissions":
		// Parsear el raw (salida de checks.File) como octal.
		got, err := strconv.ParseUint(raw, 8, 32)
		if err != nil {
			return models.AuditResult{
				Rule:         r,
				Status:       models.StatusError,
				ActualOutput: raw,
				Reason:       fmt.Sprintf("invalid octal permissions from check: %q", raw),
			}
		}

		// Parsear el expected del YAML como octal.
		want, err := strconv.ParseUint(r.Check.Expected, 8, 32)
		if err != nil {
			return models.AuditResult{
				Rule:         r,
				Status:       models.StatusError,
				ActualOutput: raw,
				Reason:       fmt.Sprintf("invalid octal permissions in rule config: %q", r.Check.Expected),
			}
		}

		// got <= want → permisos iguales o MÁS restrictivos que el máximo permitido.
		if got <= want {
			return models.AuditResult{
				Rule:         r,
				Status:       models.StatusPass,
				ActualOutput: raw,
				Reason:       "",
			}
		}

		return models.AuditResult{
			Rule:         r,
			Status:       models.StatusFail,
			ActualOutput: raw,
			Reason:       fmt.Sprintf("permissions %04o are less restrictive than %04o", got, want),
		}
	default: // Si recibimos otro valor que no sean los 4 anteriores recibimos un error por operador desconocido.
		return models.AuditResult{Rule: r, Status: models.StatusError, ActualOutput: raw, Reason: "unknown operator: " + r.Check.Operator}
	}

}
