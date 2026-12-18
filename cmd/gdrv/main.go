package main

import (
	"os"

	fleetcmd "github.com/dl-alexandre/cli-tools/command"
	"github.com/dl-alexandre/gdrv/internal/cli"
	"github.com/dl-alexandre/gdrv/pkg/version"
)

func main() {
	(fleetcmd.Config{
		Name: "gdrv", Version: version.Version, Repository: "dl-alexandre/Google-Drive-CLI",
		Model:       func() any { return &cli.CLI{} },
		Credentials: [][]string{{"GDRV_TOKEN"}, {"GDRV_CREDENTIALS_FILE"}},
	}).Start()

	os.Exit(run())
}

func run() int {
	return runWithArgs(os.Args[1:], os.Stdout, os.Stderr)
}
