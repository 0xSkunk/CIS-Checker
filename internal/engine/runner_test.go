package engine

import (
	"Hard/internal/models"
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestRunner_EmptyRules(t *testing.T) {
	fmt.Println("-------------------TEST RUNNER-------------------")

	results, err := Runner(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results == nil {
		t.Fatal("expected non-nil results slice")
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestRunner_ContextCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	rules := []models.Rule{
		{ID: "R1", Check: models.CheckConfig{Type: "command"}},
		{ID: "R2", Check: models.CheckConfig{Type: "command"}},
	}
	results, err := Runner(ctx, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	for i, r := range results {
		if r.Status != models.StatusError {
			t.Errorf("results[%d].Status: expected ERROR (not executed), got %s", i, r.Status)
		}
		if r.Reason != "not executed" {
			t.Errorf("results[%d].Reason: expected 'not executed', got %q", i, r.Reason)
		}
	}
}

func TestRunner_UnknownCheckType(t *testing.T) {
	rules := []models.Rule{
		{ID: "R1", Check: models.CheckConfig{Type: "tipo-que-no-existe"}},
	}
	results, err := Runner(context.Background(), rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != models.StatusError {
		t.Errorf("expected ERROR, got %s", results[0].Status)
	}
	if !strings.Contains(results[0].Reason, "unknown check type") {
		t.Errorf("expected reason to mention 'unknown check type', got %q", results[0].Reason)
	}
}

func TestRunner_OrderPreserved(t *testing.T) {
	// Uso "command" porque su stub devuelve siempre error determinista,
	// así el test no depende de Windows ni del estado del sistema.
	ids := []string{"A", "B", "C", "D", "E"}
	rules := make([]models.Rule, len(ids))
	for i, id := range ids {
		rules[i] = models.Rule{ID: id, Check: models.CheckConfig{Type: "command"}}
	}

	results, err := Runner(context.Background(), rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(rules) {
		t.Fatalf("expected %d results, got %d", len(rules), len(results))
	}
	for i, id := range ids {
		if results[i].Rule.ID != id {
			t.Errorf("results[%d].Rule.ID: expected %q, got %q", i, id, results[i].Rule.ID)
		}
	}
}

func TestRunner_CheckErrorPropagatesToResult(t *testing.T) {
	rules := []models.Rule{
		// R1: command con exit != 0 → error real → ERROR
		{ID: "R1", Check: models.CheckConfig{Type: "command", Target: "exit 1"}},
		// R2: file con path vacío → ErrValueNotFound → FAIL (no ERROR)
		{ID: "R2", Check: models.CheckConfig{Type: "file", Path: ""}},
	}
	results, err := Runner(context.Background(), rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// R1: error real de ejecución → ERROR
	if results[0].Status != models.StatusError {
		t.Errorf("R1: expected ERROR (command exit 1), got %s (reason=%q)",
			results[0].Status, results[0].Reason)
	}
	if results[0].Reason == "" || results[0].Reason == "not executed" {
		t.Errorf("R1: expected a real error reason, got %q", results[0].Reason)
	}

	// R2: not-found (centinela) → FAIL, no ERROR
	if results[1].Status != models.StatusFail {
		t.Errorf("R2: expected FAIL (ErrValueNotFound), got %s (reason=%q)",
			results[1].Status, results[1].Reason)
	}
	if !strings.Contains(results[1].Reason, "not found") {
		t.Errorf("R2: expected reason to mention 'not found', got %q", results[1].Reason)
	}
}

func TestRunner_PreinitializationIsOverwrittenOnExecutedRules(t *testing.T) {
	// Reglas válidas (command) → se ejecutan → el preinicializado "not executed"
	// se sobrescribe con el resultado del evaluador.
	rules := []models.Rule{
		{ID: "R1", Check: models.CheckConfig{Type: "command"}},
	}
	results, err := Runner(context.Background(), rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[0].Reason == "not executed" {
		t.Error("expected preinitialized reason to be overwritten after execution")
	}
}
