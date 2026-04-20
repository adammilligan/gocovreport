package commands

import (
	"context"
	"os"
	"path/filepath"

	"github.com/adammilligan/gocovreport/internal/coverprofile"
	"github.com/adammilligan/gocovreport/internal/report"
	"github.com/urfave/cli/v3"
)

func NewFromProfileCommand() *cli.Command {
	var isNoColor bool

	return &cli.Command{
		Name:      "from-profile",
		Usage:     "Read a coverprofile and print a table",
		ArgsUsage: "<path>",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "no-color",
				Usage:       "Disable ANSI colors in output",
				Destination: &isNoColor,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			_ = ctx
			path := cmd.Args().First()
			if path == "" {
				return cli.Exit("coverprofile path is required", 2)
			}

			absPath, err := filepath.Abs(path)
			if err != nil {
				return err
			}

			f, err := os.Open(absPath)
			if err != nil {
				return err
			}
			defer func() { _ = f.Close() }()

			profile, err := coverprofile.Parse(f)
			if err != nil {
				return err
			}

			baseDir := filepath.Dir(absPath)
			summary := report.BuildSummary(profile, report.BuildOptions{BaseDir: baseDir})
			return report.PrintVitestLikeTable(summary, report.TableOptions{
				Writer: os.Stdout,
				Color:  isColorEnabled(os.Stdout, isNoColor),
			})
		},
	}
}
