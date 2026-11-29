package main

import (
	"Hard/internal/engine"
	"Hard/internal/models"
	"Hard/internal/parser"
	"Hard/internal/platform"
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"
)

// Funcion para conocer el PATH dependiendo del SO
func know_path(so string) (string, string) {
	switch {
	case strings.Contains(so, "Windows 11"):
		return "windows_11", "rules/windows_11/*.yaml"
	case strings.Contains(so, "Server 2022"):
		return "server_2022", "rules/windows_2022/*.yaml"
	}
	return "", ""
}

func main() {
	// ctx que se cancela con Ctrl+C (SIGINT)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Obtenemos el SO y si esta usando PRIV para ejecutar.
	so, priv := platform.CheckOSPrivileges()
	if !priv {
		log.Fatal("Executed without privilegies")
	}

	// Obtenemos el PATH de los YAML
	target, path := know_path(so)

	// Cargamos los YAML y Recibimos un Slice con todos cargados.
	rules, metas, errParser := parser.Load(path, parser.Options{Target: target})
	if errParser != nil {
		// best-effort: hay reglas válidas y errores parciales
		log.Printf("warnings: %v", errParser)
		if len(rules) == 0 {
			log.Fatalf("no se pudieron cargar reglas: %v", errParser)
		}
	}
	results, err := engine.Runner(ctx, rules)
	if err != nil {
		log.Fatalf("runner: %v", err)
	}
	meta := models.ReportMeta{
		OS:         so,
		Target:     target,
		AuditedAt:  time.Now(),
		TotalRules: len(results),
	}
	for _, r := range results {
		switch r.Status {
		case models.StatusPass:
			meta.PassCount++
		case models.StatusFail:
			meta.FailCount++
		case models.StatusError:
			meta.ErrorCount++
		}
	}

	if len(metas) > 0 {
		meta.Benchmark = metas[0].Benchmark
		meta.BenchmarkVer = metas[0].Version
	}

	_ = meta // se pasa al reporter (siguiente bloque)

}
