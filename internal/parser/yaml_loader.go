package parser

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"Hard/internal/models"

	"gopkg.in/yaml.v3"
)

type Options struct {
	Target string // "windows_11", "ubuntu_24_04", ...
}

func Load(path string, opts Options) ([]models.Rule, []models.RuleFileMetadata, error) {
	var rules []models.Rule
	var metas []models.RuleFileMetadata
	var errs []error
	seen := map[string]bool{}

	files, err := filepath.Glob(path)
	if err != nil {
		return nil, nil, fmt.Errorf("glob %q: %w", path, err)
	}
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("no YAML files matched %q", path)
	}

	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
			continue
		}

		var rf models.RuleFile
		dec := yaml.NewDecoder(bytes.NewReader(content))
		dec.KnownFields(true)
		if err := dec.Decode(&rf); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
			continue
		}

		if err := validateMetadata(rf.Metadata); err != nil {
			errs = append(errs, fmt.Errorf("%s: metadata: %w", f, err))
			continue
		}

		metas = append(metas, rf.Metadata)

		for i, r := range rf.Rules {
			// Heredar section/level/applies_to del metadata si están vacíos
			if r.Section == "" {
				r.Section = rf.Metadata.Section
			}
			if r.Level == 0 {
				r.Level = rf.Metadata.Level
			}

			if err := validateRule(r); err != nil {
				errs = append(errs, fmt.Errorf("%s: rule[%d] (%s): %w", f, i, r.ID, err))
				continue
			}

			if !appliesToTarget(r, rf.Metadata, opts.Target) {
				continue
			}

			if seen[r.ID] {
				errs = append(errs, fmt.Errorf("%s: duplicate rule ID %q", f, r.ID))
				continue
			}
			seen[r.ID] = true
			rules = append(rules, r)
		}
	}

	sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })

	if len(errs) > 0 {
		return rules, metas, errors.Join(errs...)
	}
	if len(rules) == 0 {
		return nil, metas, fmt.Errorf("no rules matched target %q", opts.Target)
	}
	return rules, metas, nil
}

func validateMetadata(m models.RuleFileMetadata) error {
	if m.Benchmark == "" {
		return errors.New("benchmark is required")
	}
	if m.Version == "" {
		return errors.New("version is required")
	}
	if m.Target == "" {
		return errors.New("target is required")
	}
	return nil
}

func validateRule(r models.Rule) error {
	if r.ID == "" {
		return errors.New("id is required")
	}
	if r.Title == "" {
		return errors.New("title is required")
	}
	if r.Severity == "" {
		return errors.New("severity is required")
	}
	switch r.Severity {
	case models.SeverityLow, models.SeverityMedium, models.SeverityHigh, models.SeverityCritical:
	default:
		return fmt.Errorf("invalid severity %q", r.Severity)
	}
	if r.Check.Type == "" {
		return errors.New("check.type is required")
	}
	if r.Check.Operator == "" {
		return errors.New("check.operator is required")
	}
	if r.Check.Expected == "" {
		return errors.New("check.expected is required")
	}
	// Validación específica de operador
	switch r.Check.Operator {
	case "equals", "contains", "regex", "permissions":
	default:
		return fmt.Errorf("unknown operator %q", r.Check.Operator)
	}
	if r.Check.Operator == "permissions" {
		if _, err := strconv.ParseUint(r.Check.Expected, 8, 32); err != nil {
			return fmt.Errorf("permissions expected must be octal: %q", r.Check.Expected)
		}
	}
	return nil
}

func appliesToTarget(r models.Rule, meta models.RuleFileMetadata, target string) bool {
	if len(r.AppliesTo) == 0 {
		return meta.Target == target || meta.Target == "any"
	}
	for _, t := range r.AppliesTo {
		if t == target || t == "any" {
			return true
		}
	}
	return false
}
