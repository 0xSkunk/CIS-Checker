package engine

import (
	"errors"
	"testing"

	"Hard/internal/checks"
	"Hard/internal/models"
)

func TestEvaluator(t *testing.T) {
	// La tabla: cada fila es un caso.
	cases := []struct {
		name     string        // nombre del caso (para el output)
		rule     models.Rule   // la regla
		raw      string        // el valor del check
		execErr  error         // el error del check
		wantStat models.Status // el status esperado
		wantOut  string        // el ActualOutput esperado ("" = no comprobar)
	}{
		{
			name:     "equals PASS",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "equals", Expected: "1"}},
			raw:      "1",
			execErr:  nil,
			wantStat: models.StatusPass,
			wantOut:  "1",
		},
		{
			name:     "equals FAIL por valor distinto",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "equals", Expected: "1"}},
			raw:      "0",
			execErr:  nil,
			wantStat: models.StatusFail,
			wantOut:  "0",
		},
		{
			name:     "not found sin absent_is_compliant → FAIL",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "equals", Expected: "1"}},
			raw:      "",
			execErr:  checks.ErrValueNotFound,
			wantStat: models.StatusFail,
		},
		{
			name: "not found con absent_is_compliant → PASS",
			rule: models.Rule{Check: models.CheckConfig{
				Operator: "equals", Expected: "1", AbsentIsCompliant: true,
			}},
			raw:      "",
			execErr:  checks.ErrValueNotFound,
			wantStat: models.StatusPass,
		},
		{
			name:     "error genérico → ERROR",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "equals", Expected: "1"}},
			raw:      "",
			execErr:  errors.New("access denied"),
			wantStat: models.StatusError,
		},
		{
			name:     "operador desconocido → ERROR",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "regexp", Expected: "1"}},
			raw:      "1",
			execErr:  nil,
			wantStat: models.StatusError,
		},
		{
			name:     "regex inválida → ERROR (no FAIL)",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "regex", Expected: "[unclosed"}},
			raw:      "abc",
			execErr:  nil,
			wantStat: models.StatusError,
		},
		{
			name:     "Expected vacío → ERROR",
			rule:     models.Rule{Check: models.CheckConfig{Operator: "equals", Expected: ""}},
			raw:      "1",
			execErr:  nil,
			wantStat: models.StatusError,
		},
		// ... añade contains PASS/FAIL, regex PASS/FAIL si quieres cobertura completa
	}

	// El bucle: ejecuta cada caso como un subtest.
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := Evaluator(tc.rule, tc.raw, tc.execErr)

			if result.Status != tc.wantStat {
				t.Errorf("status: esperaba %s, obtuve %s (reason=%q)",
					tc.wantStat, result.Status, result.Reason)
			}
			if tc.wantOut != "" && result.ActualOutput != tc.wantOut {
				t.Errorf("ActualOutput: esperaba %q, obtuve %q",
					tc.wantOut, result.ActualOutput)
			}
		})
	}
}
