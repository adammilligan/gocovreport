package commands

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/adammilligan/gocovreport/internal/coverprofile"
	"github.com/adammilligan/gocovreport/internal/report"
	"github.com/urfave/cli/v3"
)

func NewRunCommand() *cli.Command {
	var coverpkg string
	var isNoColor bool
	var colorMode string

	return &cli.Command{
		Name:      "run",
		Usage:     "Run go test with a coverprofile and print a table",
		ArgsUsage: "[packages...]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "coverpkg",
				Usage:       "Value for go test -coverpkg",
				Destination: &coverpkg,
			},
			&cli.BoolFlag{
				Name:        "no-color",
				Usage:       "Disable ANSI colors in output",
				Destination: &isNoColor,
			},
			&cli.StringFlag{
				Name:        "color",
				Usage:       "Color mode: auto, always, never",
				Value:       string(ColorModeAuto),
				Destination: &colorMode,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			packages := cmd.Args().Slice()
			if len(packages) == 0 {
				packages = []string{"./..."}
			}

			baseDir, err := os.Getwd()
			if err != nil {
				return err
			}

			tmpDir, err := os.MkdirTemp("", "gocovreport-*")
			if err != nil {
				return err
			}
			defer func() { _ = os.RemoveAll(tmpDir) }()

			coverPath := filepath.Join(tmpDir, "cover.out")

			args := []string{"test"}
			args = append(args, packages...)
			args = append(args, "-coverprofile="+coverPath)
			if coverpkg != "" {
				args = append(args, "-coverpkg="+coverpkg)
			}

			testCmd := exec.CommandContext(ctx, "go", args...)
			testCmd.Stdout = os.Stdout
			testCmd.Stderr = os.Stderr
			if err := testCmd.Run(); err != nil {
				return err
			}

			f, err := os.Open(coverPath)
			if err != nil {
				return err
			}
			defer func() { _ = f.Close() }()

			profile, err := coverprofile.Parse(f)
			if err != nil {
				return err
			}

			summary := report.BuildSummary(profile, report.BuildOptions{BaseDir: baseDir})
			mode := ColorMode(colorMode)
			if isNoColor {
				mode = ColorModeNever
			}
			if err := report.PrintVitestLikeTable(summary, report.TableOptions{
				Writer: os.Stdout,
				Color:  isColorEnabled(os.Stdout, mode),
			}); err != nil {
				return err
			}

			fmt.Fprintln(os.Stdout, "Done.")
			return nil
		},
	}
}
