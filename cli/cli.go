package cli

import (
	"context"
	"fmt"
	"ictio/config"
	"ictio/model"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func InitCli() {
	cmd := &cli.Command{
		Name:  "jrx",
		Usage: "Just a simple project management CLI",
		Commands: []*cli.Command{
			testCmd,
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

var testCmd = &cli.Command{
	Name:    "test",
	Aliases: []string{"t"},
	Usage:   "Test a model response",
	Action: func(ctx context.Context, cmd *cli.Command) error {
		fileName := cmd.Args().Get(0)
		data, err := config.ReadIctioConfig(fileName)
		if err != nil {
			return fmt.Errorf("failed to read config file: %w", err)
		}
		return model.ModelTesting(data)
	},
}
