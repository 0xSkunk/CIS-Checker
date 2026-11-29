package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// helper: escribe un YAML en un directorio temporal y devuelve el glob
func writeYAML(t *testing.T, name, content string) (dir, glob string) {
	t.Helper()
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatalf("write yaml: %v", err)
	}
	return dir, filepath.Join(dir, "*.yaml")
}

const validYAML = `
metadata:
  benchmark: "CIS Test"
  version: "1.0.0"
  os: "windows"
  os_version: "11"
  target: "windows_11"
  section: "9 Firewall"
  level: 1
rules:
  - id: "TEST-002"
    title: "Segunda"
    severity: "high"
    check:
      type: "registry"
      path: "SYSTEM\\Test"
      target: "V2"
      operator: "equals"
      expected: "1"
    remediation: "fix it"
  - id: "TEST-001"
    title: "Primera"
    severity: "critical"
    check:
      type: "registry"
      path: "SYSTEM\\Test"
      target: "V1"
      operator: "equals"
      expected: "1"
    remediation: "fix it"
`

func TestLoad_ValidFile(t *testing.T) {
	_, glob := writeYAML(t, "rules.yaml", validYAML)

	rules, metas, err := Load(glob, Options{Target: "windows_11"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rules))
	}
	// Ordenadas por ID
	if rules[0].ID != "TEST-001" || rules[1].ID != "TEST-002" {
		t.Errorf("expected sorted by ID, got %q, %q", rules[0].ID, rules[1].ID)
	}
	// Herencia de section/level desde metadata
	if rules[0].Section != "9 Firewall" {
		t.Errorf("expected section inherited '9 Firewall', got %q", rules[0].Section)
	}
	if rules[0].Level != 1 {
		t.Errorf("expected level inherited 1, got %d", rules[0].Level)
	}
	// Metadata devuelta
	if len(metas) != 1 {
		t.Fatalf("expected 1 metadata, got %d", len(metas))
	}
	if metas[0].Benchmark != "CIS Test" {
		t.Errorf("expected benchmark 'CIS Test', got %q", metas[0].Benchmark)
	}
}

func TestLoad_InvalidSeverity(t *testing.T) {
	badYAML := `
metadata:
  benchmark: "CIS Test"
  version: "1.0.0"
  target: "windows_11"
rules:
  - id: "BAD-001"
    title: "Severity typo"
    severity: "critcal"
    check:
      type: "registry"
      operator: "equals"
      expected: "1"
`
	_, glob := writeYAML(t, "rules.yaml", badYAML)

	rules, _, err := Load(glob, Options{Target: "windows_11"})
	if err == nil {
		t.Fatal("expected error for invalid severity, got nil")
	}
	if !strings.Contains(err.Error(), "invalid severity") {
		t.Errorf("expected 'invalid severity' in error, got %q", err.Error())
	}
	if len(rules) != 0 {
		t.Errorf("expected 0 rules (invalid discarded), got %d", len(rules))
	}
}

func TestLoad_DuplicateID(t *testing.T) {
	dupYAML := `
metadata:
  benchmark: "CIS Test"
  version: "1.0.0"
  target: "windows_11"
rules:
  - id: "DUP-001"
    title: "Primera"
    severity: "high"
    check:
      type: "registry"
      operator: "equals"
      expected: "1"
  - id: "DUP-001"
    title: "Segunda (duplicada)"
    severity: "high"
    check:
      type: "registry"
      operator: "equals"
      expected: "1"
`
	_, glob := writeYAML(t, "rules.yaml", dupYAML)

	rules, _, err := Load(glob, Options{Target: "windows_11"})
	if err == nil {
		t.Fatal("expected error for duplicate ID, got nil")
	}
	if !strings.Contains(err.Error(), "duplicate rule ID") {
		t.Errorf("expected 'duplicate rule ID' in error, got %q", err.Error())
	}
	if len(rules) != 1 {
		t.Errorf("expected 1 rule (second duplicate discarded), got %d", len(rules))
	}
}

func TestLoad_FiltersByTarget(t *testing.T) {
	_, glob := writeYAML(t, "rules.yaml", validYAML)

	// Mismo YAML (target windows_11), pero pedimos server_2022
	rules, _, err := Load(glob, Options{Target: "server_2022"})
	if err == nil {
		t.Fatal("expected error (no rules matched), got nil")
	}
	if len(rules) != 0 {
		t.Errorf("expected 0 rules for wrong target, got %d", len(rules))
	}
	if !strings.Contains(err.Error(), "no rules matched") {
		t.Errorf("expected 'no rules matched' error, got %q", err.Error())
	}
}

func TestLoad_AppliesToOverride(t *testing.T) {
	yamlContent := `
metadata:
  benchmark: "CIS Test"
  version: "1.0.0"
  target: "windows_11"
rules:
  - id: "OVR-001"
    title: "Aplica a server_2022 aunque el archivo es windows_11"
    severity: "high"
    applies_to: ["server_2022"]
    check:
      type: "registry"
      operator: "equals"
      expected: "1"
  - id: "OVR-002"
    title: "Solo windows_11 (sin applies_to)"
    severity: "high"
    check:
      type: "registry"
      operator: "equals"
      expected: "1"
`
	_, glob := writeYAML(t, "rules.yaml", yamlContent)

	// Pedimos server_2022: solo OVR-001 (por applies_to) debe cargar
	rules, _, err := Load(glob, Options{Target: "server_2022"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(rules))
	}
	if rules[0].ID != "OVR-001" {
		t.Errorf("expected OVR-001 (applies_to match), got %q", rules[0].ID)
	}

	// Pedimos windows_11: OVR-002 sí, OVR-001 no (applies_to solo server_2022)
	rules2, _, err := Load(glob, Options{Target: "windows_11"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules2) != 1 {
		t.Fatalf("expected 1 rule for windows_11, got %d", len(rules2))
	}
	if rules2[0].ID != "OVR-002" {
		t.Errorf("expected OVR-002, got %q", rules2[0].ID)
	}
}

func TestLoad_UnknownField(t *testing.T) {
	typoYAML := `
metadata:
  benchmark: "CIS Test"
  version: "1.0.0"
  target: "windows_11"
rules:
  - id: "TYPO-001"
    title: "Campo con typo"
    severty: "high"
    check:
      type: "registry"
      operator: "equals"
      expected: "1"
`
	_, glob := writeYAML(t, "rules.yaml", typoYAML)

	_, _, err := Load(glob, Options{Target: "windows_11"})
	if err == nil {
		t.Fatal("expected error for unknown field 'severty', got nil")
	}
	// KnownFields(true) produce un error que menciona el campo desconocido
	if !strings.Contains(err.Error(), "severty") {
		t.Errorf("expected error to mention 'severty', got %q", err.Error())
	}
}
