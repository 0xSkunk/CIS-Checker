package engine

import (
	"Hard/internal/checks"
	"Hard/internal/models"
	"context"
	"fmt"
)

// Funcion principal que recibe las reglas
func Runner(ctx context.Context, rules []models.Rule) ([]models.AuditResult, error) {
	// Creamos un slice de resultados con el mismo numero de reglas que tenemos
	results := make([]models.AuditResult, len(rules))

	// Recorremos cada resultado y rellenamos con informacion, en caso de que falle alguna Gorutina, se queda rellenado como no ejecutado.
	for i := range results {
		results[i] = models.AuditResult{
			Rule:   rules[i],
			Status: models.StatusError,
			Reason: "not executed",
		}
	}

	// Recorremos cada regla y ejecutamos la funcion exec
	for _, r := range rules {
		test := exec(ctx, r)
		fmt.Println(test)

	}
	return results, nil
}

func exec(ctx context.Context, r models.Rule) models.AuditResult {
	switch r.Check.Type {
	case "registry":
		fmt.Println("Ejecuto check de registry")
		raw, err := checks.Registry(ctx, r.Check)
		return Evaluator(r, raw, err)
	case "command":
		fmt.Println("Ejecuto check de command")
		return models.AuditResult{Rule: r, Status: models.StatusError, Reason: "Unknown"}
	case "file":
		fmt.Println("Ejecuto check de file")
		return models.AuditResult{Rule: r, Status: models.StatusError, Reason: "Unknown"}
	default:
		return models.AuditResult{Rule: r, Status: models.StatusError, Reason: "Unknown"}
	}
}
