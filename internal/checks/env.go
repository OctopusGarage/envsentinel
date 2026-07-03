package checks

import (
	"bufio"
	"errors"
	"os"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/redact"
)

func EvaluateEnvVars(env []string) model.CheckResult {
	evidence := []string{}
	status := model.StatusOK

	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || !interestingKey(key) {
			continue
		}
		line := key + "=" + redact.Value(value)
		evidence = append(evidence, redact.Line(line))
		if hasChinaSignal(entry) {
			status = model.StatusHigh
		} else if isHighRiskKey(key) && status != model.StatusHigh {
			status = model.StatusWarning
		} else if status == model.StatusOK {
			status = model.StatusNotice
		}
	}

	if len(evidence) == 0 {
		return model.CheckResult{
			ID:      "env_vars",
			Title:   "Env Vars",
			Status:  model.StatusOK,
			Summary: "no proxy or Claude base URL variables found",
		}
	}

	return model.CheckResult{
		ID:             "env_vars",
		Title:          "Env Vars",
		Status:         status,
		Summary:        envSummary(status),
		Evidence:       evidence,
		Recommendation: "Remove proxy or custom Anthropic base URL values from shell startup files if they are unintended.",
	}
}

func ScanShellFiles(paths []string) model.CheckResult {
	evidence := []string{}
	status := model.StatusOK

	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			evidence = append(evidence, path+": unreadable")
			if status == model.StatusOK {
				status = model.StatusNotice
			}
			continue
		}

		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		lineNo := 0
		for scanner.Scan() {
			lineNo++
			line := scanner.Text()
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") {
				continue
			}
			key := line
			if strings.Contains(line, "=") {
				before, _, _ := strings.Cut(line, "=")
				key = before
			}
			if !interestingLine(line) {
				continue
			}
			evidence = append(evidence, path+":"+itoa(lineNo)+" "+redact.Line(strings.TrimSpace(line)))
			if hasChinaSignal(line) {
				status = model.StatusHigh
			} else if isHighRiskLine(line) && status != model.StatusHigh {
				status = model.StatusWarning
			} else if status == model.StatusOK && interestingKey(key) {
				status = model.StatusNotice
			}
		}
		if err := scanner.Err(); err != nil {
			evidence = append(evidence, path+": scan error: "+err.Error())
			if status == model.StatusOK {
				status = model.StatusNotice
			}
		}
		_ = file.Close()
	}

	if len(evidence) == 0 {
		return model.CheckResult{
			ID:      "shell_files",
			Title:   "Shell Files",
			Status:  model.StatusOK,
			Summary: "no proxy-like shell startup entries found",
		}
	}

	return model.CheckResult{
		ID:             "shell_files",
		Title:          "Shell Files",
		Status:         status,
		Summary:        "proxy or Claude-related shell startup entries found",
		Evidence:       evidence,
		Recommendation: "Review these lines and remove stale exports after backing up the file.",
	}
}

func interestingKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(key, "proxy") ||
		strings.Contains(key, "anthropic") ||
		strings.Contains(key, "claude") ||
		strings.Contains(key, "base_url") ||
		strings.Contains(key, "api_base")
}

func interestingLine(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "proxy") ||
		strings.Contains(lower, "anthropic") ||
		strings.Contains(lower, "base_url") ||
		strings.Contains(lower, "api_base") ||
		strings.Contains(lower, "claude_config_dir") ||
		strings.Contains(lower, "claude_code_")
}

func isHighRiskKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(key, "anthropic_base_url") || strings.Contains(key, "base_url")
}

func isHighRiskLine(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "anthropic_base_url") || strings.Contains(lower, "base_url")
}

func envSummary(status model.Status) string {
	if status == model.StatusHigh {
		return "China-related proxy or endpoint signal found"
	}
	if status == model.StatusWarning {
		return "custom Claude endpoint variable found"
	}
	return "proxy-like environment variables found, no China signal"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := [20]byte{}
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
