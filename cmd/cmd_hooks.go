package cmd

import (
	"github.com/urfave/cli/v3"
)

func createHooks() *cli.Command {
	return &cli.Command{
		Name:  "hooks",
		Usage: "Hooks management.",
		Commands: []*cli.Command{
			createHooksRun(),
		},
	}
}
