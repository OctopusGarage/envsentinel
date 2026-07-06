package main

import (
	"os"

	"github.com/OctopusGarage/envsentinel/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
