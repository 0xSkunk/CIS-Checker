package models

import "time"

// --- Tipos base ---

type Status string

const (
	StatusPass  Status = "PASS"
	StatusFail  Status = "FAIL"
	StatusWarn  Status = "WARN"
	StatusError Status = "ERROR"
)

type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// --- Check config ---

type CheckConfig struct {
	Type              string `yaml:"type"`
	Path              string `yaml:"path"`
	Target            string `yaml:"target"`
	Operator          string `yaml:"operator"`
	Expected          string `yaml:"expected"`
	AbsentIsCompliant bool   `yaml:"absent_is_compliant"`
}

// --- Regla individual ---

type Rule struct {
	ID          string      `yaml:"id"`
	Title       string      `yaml:"title"`
	Description string      `yaml:"description"`
	Severity    Severity    `yaml:"severity"`
	Section     string      `yaml:"section"` // "9.1", heredable del archivo
	Level       int         `yaml:"level"`   // 1 o 2 (CIS); 0 = hereda del archivo
	Tags        []string    `yaml:"tags"`
	References  []string    `yaml:"references"`
	AppliesTo   []string    `yaml:"applies_to"` // vacío = hereda target del archivo
	Check       CheckConfig `yaml:"check"`
	Remediation string      `yaml:"remediation"`
}

// --- Cabecera del archivo YAML ---

type RuleFileMetadata struct {
	Benchmark string `yaml:"benchmark"`
	Version   string `yaml:"version"`
	OS        string `yaml:"os"`
	OSVersion string `yaml:"os_version"`
	Target    string `yaml:"target"`
	Section   string `yaml:"section"`
	Level     int    `yaml:"level"`
}

type RuleFile struct {
	Metadata RuleFileMetadata `yaml:"metadata"`
	Rules    []Rule           `yaml:"rules"`
}

// --- Resultado de una regla ---

type AuditResult struct {
	Rule         Rule
	Status       Status
	ActualOutput string
	Reason       string
	Duration     time.Duration
}

// --- Metadata de la auditoría (a nivel global) ---

type ReportMeta struct {
	OS           string
	OSVersion    string
	Target       string
	Benchmark    string
	BenchmarkVer string
	AuditedAt    time.Time
	ToolVersion  string
	TotalRules   int
	PassCount    int
	FailCount    int
	ErrorCount   int
}
