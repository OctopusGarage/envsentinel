package checks

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
	"github.com/OctopusGarage/envsentinel/internal/redact"
)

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
			evidence = append(evidence, path+":"+strconv.Itoa(lineNo)+" "+redact.Line(strings.TrimSpace(line)))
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

func interestingLine(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "proxy") ||
		strings.Contains(lower, "anthropic") ||
		strings.Contains(lower, "base_url") ||
		strings.Contains(lower, "api_base") ||
		strings.Contains(lower, "claude_config_dir") ||
		strings.Contains(lower, "claude_code_")
}

func isHighRiskLine(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "anthropic_base_url") || strings.Contains(lower, "base_url")
}
