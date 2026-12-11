package cmd

import (
	"context"

	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/root"
	"github.com/urfave/cli/v3"
)

func createHooksRun() *cli.Command {
	return &cli.Command{
		Name:   "run",
		Usage:  "Run the hook scripts deferred by the previous runs.",
		Action: hooksRun,
		Flags:  flags.CreateHooksRunFlags(),
	}
}

func hooksRun(ctx context.Context, cmd *cli.Command) error {
	cfg, err := loadConfiguration(cmd)
	if err != nil {
		return err
	}

	return root.RunDeferredHooks(ctx, cfg, cmd.Bool(flags.FlgKeep))
}
