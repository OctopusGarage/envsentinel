package cli

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/OctopusGarage/envsentinel/internal/config"
)

func runConfig(args []string, stdout io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "config requires path, init, or show")
		return 2
	}
	switch args[0] {
	case "path":
		fmt.Fprintln(stdout, config.DefaultPath())
		return 0
	case "init":
		fs := flag.NewFlagSet("config init", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		path := fs.String("path", config.DefaultPath(), "config file path")
		force := fs.Bool("force", false, "overwrite existing config")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if err := config.Init(*path, *force); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Fprintf(stdout, "Created %s\n", *path)
		return 0
	case "show":
		fs := flag.NewFlagSet("config show", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		path := fs.String("path", config.DefaultPath(), "config file path")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		data, err := os.ReadFile(*path)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Fprint(stdout, config.ExampleJSON())
				return 0
			}
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Fprint(stdout, string(data))
		if len(data) == 0 || data[len(data)-1] != '\n' {
			fmt.Fprintln(stdout)
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown config command %q\n", args[0])
		return 2
	}
}
