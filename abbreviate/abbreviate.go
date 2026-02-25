package abbreviate

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/potsbo/tsuimux/config"
)

func evalShell(s string) (string, error) {
	out, err := exec.Command("sh", "-c", fmt.Sprintf("echo %s", s)).Output()
	if err != nil {
		return "", fmt.Errorf("shell eval %q: %w", s, err)
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func applyRule(s string, r config.Rule, ignoreErrors bool) (string, error) {
	if r.FromShell != "" {
		expanded, err := evalShell(r.FromShell)
		if err != nil {
			if ignoreErrors {
				return s, nil
			}
			return "", err
		}
		return strings.Replace(s, expanded, r.To, 1), nil
	}

	re, err := regexp.Compile(r.FromRegex)
	if err != nil {
		if ignoreErrors {
			return s, nil
		}
		return "", fmt.Errorf("compiling regex %q: %w", r.FromRegex, err)
	}
	return re.ReplaceAllString(s, r.To), nil
}

func sanitizeSessionName(s string) string {
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, ":", "_")
	return s
}

func Abbreviate(path string, rules []config.Rule, ignoreErrors bool) (string, error) {
	result := path
	for _, r := range rules {
		if err := r.Validate(); err != nil {
			if ignoreErrors {
				continue
			}
			return "", err
		}
		var err error
		result, err = applyRule(result, r, ignoreErrors)
		if err != nil {
			return "", err
		}
	}
	return sanitizeSessionName(result), nil
}
