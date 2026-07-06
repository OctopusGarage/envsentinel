package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func runCompletion(args []string, stdout io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "completion requires shell name")
		return 2
	}
	if args[0] == "install" {
		return runCompletionInstall(args[1:], stdout)
	}
	switch args[0] {
	case "zsh":
		fmt.Fprint(stdout, zshCompletionScript())
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unsupported completion shell %q\n", args[0])
		return 2
	}
}

func runCompletionInstall(args []string, stdout io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "completion install requires shell name")
		return 2
	}
	switch args[0] {
	case "zsh":
		fs := flag.NewFlagSet("completion install zsh", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		path := fs.String("path", defaultZshCompletionPath(), "completion file path")
		zshrc := fs.String("zshrc", defaultZshrcPath(), "zshrc file path")
		updateZshrc := fs.Bool("update-zshrc", false, "add completion directory to zsh fpath")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if err := installZshCompletion(*path, *zshrc, *updateZshrc); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Fprintf(stdout, "Installed zsh completion to %s\n", *path)
		if *updateZshrc {
			fmt.Fprintf(stdout, "Updated zsh fpath in %s\n", *zshrc)
		} else {
			fmt.Fprintln(stdout, "Add `fpath=(~/.zfunc $fpath)` to ~/.zshrc if completion is not already configured.")
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unsupported completion shell %q\n", args[0])
		return 2
	}
}

func installZshCompletion(path, zshrc string, updateZshrc bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(zshCompletionScript()), 0644); err != nil {
		return err
	}
	if !updateZshrc {
		return nil
	}
	return ensureZshCompletionPath(zshrc, filepath.Dir(path))
}

func ensureZshCompletionPath(zshrc, completionDir string) error {
	if zshrc == "" {
		return fmt.Errorf("zshrc path is empty")
	}
	if zshrcHasCompletionPath(zshrc, completionDir) {
		return nil
	}
	data, err := os.ReadFile(zshrc)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)
	line := fmt.Sprintf("fpath=(%q $fpath)\n", completionDir)
	if idx := strings.Index(text, "compinit"); idx >= 0 {
		start := strings.LastIndex(text[:idx], "\n")
		insertAt := 0
		if start >= 0 {
			insertAt = start + 1
		}
		text = text[:insertAt] + line + text[insertAt:]
	} else {
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += line
	}
	if err := os.MkdirAll(filepath.Dir(zshrc), 0700); err != nil {
		return err
	}
	if len(data) > 0 {
		backupPath := zshrc + ".bak.envsentinel." + time.Now().Format("20060102150405.000000000")
		if err := os.WriteFile(backupPath, data, 0600); err != nil {
			return err
		}
	}
	return os.WriteFile(zshrc, []byte(text), 0600)
}

func zshrcHasCompletionPath(zshrc, completionDir string) bool {
	data, err := os.ReadFile(zshrc)
	if err != nil {
		return false
	}
	text := string(data)
	if strings.Contains(text, completionDir) {
		return true
	}
	home, err := os.UserHomeDir()
	if err == nil && completionDir == filepath.Join(home, ".zfunc") {
		return strings.Contains(text, "~/.zfunc") ||
			strings.Contains(text, "$HOME/.zfunc")
	}
	return false
}

func defaultZshCompletionPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".zfunc", "_envsentinel")
}

func defaultZshrcPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".zshrc")
}

func zshCompletionScript() string {
	return `#compdef envsentinel

_envsentinel() {
  local -a commands
  commands=(
    'analyse:check local environment signals'
    'analyze:alias for analyse'
    'fix:preview safe cleanup actions'
    'config:manage configuration file'
    'completion:print shell completion script'
    'doctor:check envsentinel installation'
    'inspect:show one focused check group'
    'rules:show built-in signal rules'
  )

  _arguments -C \
    '(-h --help)'{-h,--help}'[show help]' \
    '(-v --version)'{-v,--version}'[show version]' \
    '1:command:->command' \
    '*::arg:->args'

  case $state in
    command)
      _describe 'command' commands
      ;;
    args)
      case $words[2] in
        analyse|analyze)
          _arguments \
            '--json[output JSON]' \
            '--no-network[skip network exit check]' \
            '--verbose[show verified details]' \
            '--explain[show rule explanations]' \
            '--quiet[print only clear, review, or high]' \
            '--browser[include browser fingerprint check]' \
            '--browser-dir=[browser detector directory]:dir:_files -/' \
            '--config=[config file path]:file:_files'
          ;;
        fix)
          _arguments \
            '--dry-run[preview fix actions without changing files]' \
            '--config=[config file path]:file:_files'
          ;;
        config)
          _arguments \
            '1:config command:(path init show)' \
            '--force[overwrite existing config]' \
            '--path=[config file path]:file:_files'
          ;;
        completion)
          _arguments \
            '1:completion command:(zsh install)' \
            '2:shell:(zsh)' \
            '--path=[completion file path]:file:_files' \
            '--zshrc=[zshrc file path]:file:_files' \
            '--update-zshrc[add completion directory to zsh fpath]'
          ;;
        inspect)
          _arguments \
            '1:section:(shell proxy network device tools browser all)' \
            '--no-network[skip network exit check]' \
            '--browser-dir=[browser detector directory]:dir:_files -/' \
            '--config=[config file path]:file:_files'
          ;;
      esac
      ;;
  esac
}

_envsentinel "$@"
`
}
