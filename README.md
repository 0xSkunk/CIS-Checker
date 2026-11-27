# CIS Checker

**Languages:** English | [Español](README.es.md)

**A Linux and Windows hardening auditor based on CIS Benchmarks.**

`CIS Checker` is a Go-based CLI tool that evaluates the hardening level of an operating system by comparing its actual configuration against the security controls defined in CIS Benchmarks. It generates console reports and JSON/HTML output, and is designed to be distributed as a single, portable binary with no external dependencies.

**Status:** MVP functional. Currently supports Windows registry checks (`registry`), `equals`, `contains` and `regex` operators, and the `absent_is_compliant` semantics. `command` and `file` checks are under development.

## Table of Contents

- [Features](#features)
- [How It Works](#how-it-works)
- [Installation](#installation)
- [Usage](#usage)
- [Project Structure](#project-structure)
- [Roadmap](#roadmap)
- [License](#license)

## Features

- **Declarative engine:** Security rules are defined in external YAML files. You can add or update security controls without recompiling the application.
- **Platform detection:** Automatically identifies the operating system and its version, loading only the applicable rules.
- **Native checks:**
  - `registry` (Windows): Reads DWORD and QWORD registry values, including missing-value detection and `absent_is_compliant` semantics.
- **Flexible evaluator:** Supports `equals`, `contains` and `regex` operators. Distinguishes between compliance failures (`FAIL`) and execution errors (`ERROR`).
- **Reporting:** Console output and JSON/HTML export (under development).

## How It Works

The execution workflow is designed to be simple and modular:

1. **Detection:** `platform` identifies the operating system, its version, and whether the application is running with elevated privileges.
2. **Loading:** `parser` reads YAML files from `rules/<os>/<version>/`, validates each rule, and filters them according to the detected target platform.
3. **Execution:** `engine.Runner` orchestrates rule execution (sequentially for now, with concurrency planned for a future release). For each rule, `exec` dispatches the corresponding check through `checks`.
4. **Evaluation:** The check returns the raw value and any execution error. `evaluator.Evaluate` compares the result against the YAML-defined `expected` value using the specified `operator`, producing an `AuditResult` (`PASS`, `FAIL`, or `ERROR`).
5. **Reporting:** The `AuditResult` is formatted for console output or serialized into JSON/HTML.

## Installation

**Requirements:**

- Go 1.21 or later.
- On Windows, running as Administrator is recommended for registry checks.

**Build from source:**

```bash
git clone https://github.com/your-username/Hardening.git
cd Hardening
go build -o hardening .
```

This generates a `hardening` binary (or `hardening.exe` on Windows) that can be executed directly.

## Usage

The tool does not require any command-line flags. It automatically detects the operating system and executes the available rules.

```bash
./hardening
```

## Example Output (Windows)

```text
[PASS] WIN11-FW-001 — Enable the Firewall on the Domain profile
[FAIL] WIN11-FW-002 — Enable the Firewall on the Private profile
    value "0" != expected "1"
[PASS] WIN11-FW-003 — Block inbound connections by default
    value not present; secure OS default applies
```

## YAML Rule Structure

Example of a security rule definition:

```yaml
- id: "WIN11-FW-001"
  title: "Enable the Firewall on the Domain profile"
  description: "Protects devices connected to domain networks..."
  os: "windows"
  severity: "critical"
  check:
    type: "registry"
    path: "SYSTEM\\CurrentControlSet\\Services\\SharedAccess\\Parameters\\FirewallPolicy\\DomainProfile"
    target: "EnableFirewall"
    operator: "equals"
    expected: "1"
    # absent_is_compliant: true  # Optional: assumes the secure OS default when the value is missing.
  remediation: "Run 'Set-NetFirewallProfile -Profile Domain -Enabled True' in PowerShell."
```

## Roadmap

- [x] Registry checks (DWORD/QWORD and missing values).
- [x] Evaluator with `equals`, `contains` and `regex` operators.
- [x] `absent_is_compliant` semantics.
- [ ] Concurrent execution in the runner (`errgroup`, `recover`, timeouts).
- [ ] `command` check (shell command execution).
- [ ] `file` check (POSIX permissions on Linux).
- [ ] Console reporter with colors and tables.
- [ ] Self-contained JSON and HTML reporters.
- [ ] `permissions` operator.

## License

See [LICENSE](LICENSE) for details.