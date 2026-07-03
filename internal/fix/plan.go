package fix

import (
	"fmt"
	"strings"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

type Action struct {
	Title       string
	Description string
	Command     string
}

func Plan(rep model.Report) []Action {
	actions := []Action{}
	for _, check := range rep.Checks {
		switch check.ID {
		case "git":
			actions = append(actions, gitActions(check)...)
		case "claude_config":
			if check.Status == model.StatusHigh || check.Status == model.StatusWarning {
				actions = append(actions, Action{
					Title:       "Review Claude settings",
					Description: "Back up ~/.claude/settings.json, then remove unintended endpoint/model env entries.",
				})
			}
		case "shell_files":
			if check.Status == model.StatusHigh || check.Status == model.StatusWarning {
				actions = append(actions, Action{
					Title:       "Review shell startup files",
					Description: "Move or remove China-related endpoint/provider lines from shell startup files.",
				})
			}
		}
	}
	return actions
}

func RenderDryRun(actions []Action) string {
	var b strings.Builder
	b.WriteString("Env Sentinel Fix Preview\n")
	b.WriteString("─────────────────────\n\n")
	if len(actions) == 0 {
		b.WriteString("No fixable actions found.\n")
		return b.String()
	}
	for i, action := range actions {
		fmt.Fprintf(&b, "%d. %s\n", i+1, action.Title)
		if action.Description != "" {
			fmt.Fprintf(&b, "   %s\n", action.Description)
		}
		if action.Command != "" {
			fmt.Fprintf(&b, "   Run: %s\n", action.Command)
		}
	}
	return b.String()
}

func gitActions(check model.CheckResult) []Action {
	actions := []Action{}
	for _, evidence := range check.Evidence {
		key, _, ok := strings.Cut(evidence, "=")
		if !ok {
			continue
		}
		switch key {
		case "http.proxy", "https.proxy":
			actions = append(actions, Action{
				Title:       "Unset Git " + key,
				Description: "Remove global Git proxy if it is no longer needed.",
				Command:     "git config --global --unset " + key,
			})
		}
	}
	return actions
}
