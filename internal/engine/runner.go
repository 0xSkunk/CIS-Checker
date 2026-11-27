package engine

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"Hard/internal/checks"
	"Hard/internal/models"
)

// Tiempo máximo por regla. Una regla que no termine en este plazo
// se cancela y se marca como ERROR
const perRuleTimeout = 30 * time.Second

func Runner(ctx context.Context, rules []models.Rule) ([]models.AuditResult, error) {
	// Iniciamos Slice de results donde iremos recogiendo los resultados
	results := make([]models.AuditResult, len(rules))
	// Rellenamos el Slice con resultados predeterminados, si alguna regla falla el programa podra continuar.
	for i := range results {
		results[i] = models.AuditResult{
			Rule:   rules[i],
			Status: models.StatusError,
			Reason: "not executed",
		}
	}
	// Si no hay reglas se devuelve el Slice vacio
	if len(rules) == 0 {
		return results, nil
	}

	// Límite de concurrencia: el numero de nucleos que el procesador tenga
	limit := runtime.NumCPU()
	if limit < 1 {
		limit = 1
	}
	// Sem es como un semaforo, indica si hay slot o no
	sem := make(chan struct{}, limit)

	// Cuenta las Goroutines vivas
	var wg sync.WaitGroup

	// Bucle que recorre todas las reglas
	for i, r := range rules {
		if ctx.Err() != nil {
			break // las restantes quedan con "not executed"
		}

		sem <- struct{}{} // adquiere slot; bloquea el bucle si estamos al límite
		wg.Add(1)         // Añade 1 a las Goroutinas vivas.

		go func(idx int, rule models.Rule) { //Creamos la Goroutina
			defer wg.Done()          // Cuando acabe decrementa el contador de Goroutinas
			defer func() { <-sem }() // libera slot siempre, pase lo que pase

			// Defensa por si exec da algun tipo de fallo
			defer func() {
				if rec := recover(); rec != nil {
					results[idx] = models.AuditResult{
						Rule:   rule,
						Status: models.StatusError,
						Reason: fmt.Sprintf("panic: %v", rec),
					}
				}
			}()
			// ejecutamos exec
			results[idx] = exec(ctx, rule)
		}(i, r)
	}

	wg.Wait() // Espera a que todas las Goroutinas estan terminadas y ya termina y manda el results.
	return results, nil
}

func exec(ctx context.Context, r models.Rule) models.AuditResult {
	// Timeout por regla. Debe ir AQUÍ, no en el bucle de Run.
	// Si va en Run, acumulas un cancel por regla viva hasta el final.
	ruleCtx, cancel := context.WithTimeout(ctx, perRuleTimeout)
	defer cancel()

	switch r.Check.Type {
	case "registry":
		raw, execErr := checks.Registry(ruleCtx, r.Check)
		return Evaluator(r, raw, execErr)
	case "command":
		raw, execErr := checks.Command(ruleCtx, r.Check)
		return Evaluator(r, raw, execErr)
	case "file":
		raw, execErr := checks.File(ruleCtx, r.Check)
		return Evaluator(r, raw, execErr)
	default:
		return models.AuditResult{
			Rule:   r,
			Status: models.StatusError,
			Reason: "unknown check type: " + r.Check.Type,
		}
	}
}
