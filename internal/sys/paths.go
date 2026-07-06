package sys

import (
	"os"
	"path/filepath"
)

// DefaultShellFiles returns the list of shell startup files to scan.
func DefaultShellFiles() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".zshenv"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".profile"),
	}
}

// DefaultClaudeSettingsPath returns the conventional Claude settings path.
func DefaultClaudeSettingsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", "settings.json")
}

// DefaultNetworkCachePath returns the conventional network cache path.
func DefaultNetworkCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cache", "envsentinel", "ipinfo.json")
}
