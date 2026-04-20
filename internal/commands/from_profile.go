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
	return &cli.Command{
		Name:      "from-profile",
		Usage:     "Прочитать coverprofile и вывести таблицу",
		ArgsUsage: "<path>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			_ = ctx
			path := cmd.Args().First()
			if path == "" {
				return cli.Exit("нужно указать путь к coverprofile", 2)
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
			return report.PrintVitestLikeTable(summary, report.TableOptions{Writer: os.Stdout})
		},
	}
}
