package cmd

import (
	"context"
	"errors"

	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/root"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/urfave/cli/v3"
)

// CreateRootCommand Creates the root CLI command.
func CreateRootCommand() *cli.Command {
	return &cli.Command{
		Name:                  "lego",
		Usage:                 "ACME client written in Go",
		EnableShellCompletion: true,
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			setUpLogger(cmd, nil)

			if cmd.NArg() > 0 && cmd.Command(cmd.Args().First()) == nil {
				return ctx, errors.New("unknown command")
			}

			return ctx, nil
		},
		Action:   rootRun,
		Flags:    flags.CreateRootFlags(),
		Commands: createCommands(),
	}
}

// createCommands Creates all CLI commands.
func createCommands() []*cli.Command {
	return []*cli.Command{
		createRun(),
		createCertificates(),
		createAccounts(),
		createArchives(),
		createHooks(),
		createValidate(),
		createDNSHelp(),
		createMigrate(),
	}
}

func rootRun(ctx context.Context, cmd *cli.Command) error {
	cfg, err := loadConfiguration(cmd)
	if err != nil {
		return err
	}

	err = root.Process(ctx, cfg, getRootOptions(cmd))
	if err != nil {
		return err
	}

	store := storage.NewConfigurationStorage(cfg.Storage)

	return store.Backup(cfg)
}

func getRootOptions(cmd *cli.Command) root.Options {
	return root.Options{
		CertificateIDs: cmd.StringSlice(flags.FlgCertFilter),
		RenewForce:     cmd.Bool(flags.FlgRenewForce),
		Renew: root.RenewOverrides{
			Days:                   flagValue(cmd, flags.FlgRenewDays, cmd.Int),
			ReuseKey:               flagValue(cmd, flags.FlgReuseKey, cmd.Bool),
			DisableRandomSleep:     flagValue(cmd, flags.FlgNoRandomSleep, cmd.Bool),
			ARIDisable:             flagValue(cmd, flags.FlgARIDisable, cmd.Bool),
			ARIWaitToRenewDuration: flagValue(cmd, flags.FlgARIWaitToRenewDuration, cmd.Duration),
		},
		DeployForce:     cmd.Bool(flags.FlgDeployForce),
		KeepGoingHooks:  cmd.Bool(flags.FlgKeepGoingHooks),
		KeepGoingObtain: cmd.Bool(flags.FlgKeepGoingObtain),
	}
}

// flagValue returns the value of the flag if it is set, or nil.
func flagValue[T any](cmd *cli.Command, name string, get func(string) T) *T {
	if !cmd.IsSet(name) {
		return nil
	}

	value := get(name)

	return &value
}
