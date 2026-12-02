package params

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func Check(m map[string]any, allowed ...string) error {
	for k := range m {
		ok := false
		for _, a := range allowed {
			if k == a {
				ok = true
			}
		}
		if !ok {
			return fmt.Errorf("unknown parameter %q", k)
		}
	}
	return nil
}
func String(m map[string]any, k, def string) (string, error) {
	v, ok := m[k]
	if !ok {
		return def, nil
	}
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("%s must be a nonempty string", k)
	}
	return s, nil
}
func Int(m map[string]any, k string, def, min, max int) (int, error) {
	v, ok := m[k]
	if !ok {
		return def, nil
	}
	var n int
	switch x := v.(type) {
	case int:
		n = x
	case float64:
		if math.Trunc(x) != x || x < float64(min) || x > float64(max) {
			return 0, fmt.Errorf("invalid %s", k)
		}
		n = int(x)
	default:
		return 0, fmt.Errorf("%s must be an integer", k)
	}
	if n < min || n > max {
		return 0, fmt.Errorf("%s must be between %d and %d", k, min, max)
	}
	return n, nil
}
func Timestamp(s string) error {
	parts := strings.Split(s, ":")
	if len(parts) != 1 && len(parts) != 3 {
		return fmt.Errorf("invalid timestamp")
	}
	for _, p := range parts {
		v, e := strconv.ParseFloat(p, 64)
		if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("invalid timestamp")
		}
	}
	return nil
}
func Output(workspace, name string) (string, error) {
	if workspace == "" {
		return "", fmt.Errorf("workspace required")
	}
	if err := os.MkdirAll(workspace, 0755); err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(workspace, name))
}
