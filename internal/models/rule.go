package models

type CheckConfig struct {
	Type              string `yaml:"type"`                // "command", "file", "registry"
	Path              string `yaml:"path"`                // ruta de la clave, sin HKLM\
	Target            string `yaml:"target"`              // nombre del valor
	Operator          string `yaml:"operator"`            // "equals", "contains", "regex", "permissions"
	Expected          string `yaml:"expected"`            // string, no int
	AbsentIsCompliant bool   `yaml:"absent_is_compliant"` // Para reglas que parece que no existen pero pro defecto estan activadas.
	// Especificar el true en este tipo de reglas. Por defecto es false y funciona normal.
}

type Rule struct {
	ID          string      `yaml:"id"`
	Title       string      `yaml:"title"`
	Description string      `yaml:"description"`
	OS          string      `yaml:"os"`       // "linux" o "windows"
	Severity    string      `yaml:"severity"` // "low", "medium", "high", "critical"
	Check       CheckConfig `yaml:"check"`
	Remediation string      `yaml:"remediation"`
}

type Status string

const (
	StatusPass  Status = "PASS"
	StatusFail  Status = "FAIL"
	StatusWarn  Status = "WARN"
	StatusError Status = "ERROR"
)

type AuditResult struct {
	Rule         Rule
	Status       Status // "PASS", "FAIL", "WARN", "ERROR"
	ActualOutput string
	Reason       string
}
