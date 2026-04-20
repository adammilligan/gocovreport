package main

import (
	"context"
	"fmt"
	"os"

	"github.com/adammilligan/gocovreport/internal/commands"
	"github.com/urfave/cli/v3"
)

func main() {
	root := &cli.Command{
		Name:  "gocovreport",
		Usage: "Pretty terminal coverage report for Go tests (coverprofile)",
		Commands: []*cli.Command{
			commands.NewRunCommand(),
			commands.NewFromProfileCommand(),
		},
	}

	if err := root.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
