package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/OctopusGarage/envsentinel/internal/config"
	"github.com/OctopusGarage/envsentinel/internal/sys"
)

func runDoctor(stdout io.Writer) int {
	fmt.Fprintln(stdout, "Env Sentinel Doctor")
	fmt.Fprintln(stdout, "────────────────")
	writeDoctorRow(stdout, "Binary", doctorBinary())
	writeDoctorRow(stdout, "Config", doctorConfig(config.DefaultPath()))
	writeDoctorRow(stdout, "Network Cache", doctorFile(sys.DefaultNetworkCachePath(), "cache file exists", "cache file not found"))
	writeDoctorRow(stdout, "Completion", doctorCompletion(defaultZshCompletionPath(), defaultZshrcPath()))
	return 0
}

func writeDoctorRow(stdout io.Writer, label, detail string) {
	fmt.Fprintf(stdout, "  %-14s %s\n", label, detail)
}

func doctorBinary() string {
	path, err := exec.LookPath("envsentinel")
	if err != nil {
		return "not found in PATH"
	}
	return "found at " + path
}

func doctorConfig(path string) string {
	if path == "" {
		return "default path unavailable"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "not found at " + path
		}
		return "not readable: " + err.Error()
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return "empty at " + path
	}
	if _, err := config.Load(path); err != nil {
		return "invalid: " + err.Error()
	}
	return "readable at " + path
}

func doctorFile(path, okText, missingText string) string {
	if path == "" {
		return "path unavailable"
	}
	if info, err := os.Stat(path); err == nil {
		age := time.Since(info.ModTime()).Round(time.Second)
		if age < 0 {
			age = 0
		}
		return fmt.Sprintf("%s (%s, age %s)", okText, path, age)
	} else if os.IsNotExist(err) {
		return missingText + " at " + path
	} else {
		return "not readable: " + err.Error()
	}
}

func doctorCompletion(path, zshrc string) string {
	if path == "" {
		return "path unavailable"
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "zsh completion not installed at " + path
		}
		return "not readable: " + err.Error()
	}
	if !zshrcHasCompletionPath(zshrc, filepath.Dir(path)) {
		return fmt.Sprintf("zsh completion installed (%s, age %s), fpath not configured", path, time.Since(info.ModTime()).Round(time.Second))
	}
	return fmt.Sprintf("zsh completion installed (%s, age %s)", path, time.Since(info.ModTime()).Round(time.Second))
}
