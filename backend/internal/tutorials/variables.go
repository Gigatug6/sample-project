package tutorials

import (
	"fmt"
	"regexp"
)

// Variable is a value the reader can customise (for example a node hostname).
// Tutorials reference it as {{key}} in their Markdown; the browser substitutes
// the reader's preference (stored in a cookie) or the default.
type Variable struct {
	Key         string `yaml:"key" json:"key"`
	Label       string `yaml:"label" json:"label"`
	Type        string `yaml:"type" json:"type"`
	Default     string `yaml:"default" json:"default"`
	Group       string `yaml:"group" json:"group"`
	Description string `yaml:"description" json:"description"`
}

// Value patterns per variable type. Keep in sync with frontend/src/preferences.ts.
// They are deliberately strict: the values end up in shell commands that readers
// copy and paste, so shell metacharacters must never be accepted.
var typePatterns = map[string]*regexp.Regexp{
	"hostname": regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`),
	"ip":       regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(25[0-5]|2[0-4]\d|1?\d?\d)$`),
	"cidr":     regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(25[0-5]|2[0-4]\d|1?\d?\d)/(\d|[12]\d|3[0-2])$`),
	"port":     regexp.MustCompile(`^([1-9]\d{0,3}|[1-5]\d{4}|6[0-4]\d{3}|65[0-4]\d{2}|655[0-2]\d|6553[0-5])$`),
	"username": regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`),
	"text":     regexp.MustCompile(`^[A-Za-z0-9._:/@+=-]{1,64}$`),
}

var (
	keyPattern         = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	placeholderPattern = regexp.MustCompile(`\{\{([a-z][a-z0-9_]*)\}\}`)
)

// ValidValue reports whether value is acceptable for a variable of the given type.
func ValidValue(typ, value string) bool {
	re, ok := typePatterns[typ]
	return ok && re.MatchString(value)
}

// validateVariables checks the definitions of one tutorial.
func validateVariables(vars []Variable) error {
	seen := map[string]bool{}
	for i := range vars {
		v := &vars[i]
		if !keyPattern.MatchString(v.Key) {
			return fmt.Errorf("variable %q: key must match %s", v.Key, keyPattern)
		}
		if seen[v.Key] {
			return fmt.Errorf("variable %q is declared twice", v.Key)
		}
		seen[v.Key] = true
		if v.Label == "" {
			return fmt.Errorf("variable %q: label is required", v.Key)
		}
		re, ok := typePatterns[v.Type]
		if !ok {
			return fmt.Errorf("variable %q: unknown type %q", v.Key, v.Type)
		}
		if !re.MatchString(v.Default) {
			return fmt.Errorf("variable %q: default %q is not a valid %s", v.Key, v.Default, v.Type)
		}
		if v.Group == "" {
			v.Group = "General"
		}
	}
	return nil
}

// checkPlaceholders makes sure every {{key}} used in a step body is declared,
// which catches typos at startup instead of showing raw {{...}} to readers.
func checkPlaceholders(body string, vars []Variable) error {
	declared := make(map[string]bool, len(vars))
	for _, v := range vars {
		declared[v.Key] = true
	}
	for _, m := range placeholderPattern.FindAllStringSubmatch(body, -1) {
		if !declared[m[1]] {
			return fmt.Errorf("undeclared variable {{%s}}", m[1])
		}
	}
	return nil
}
