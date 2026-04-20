package commands

import (
	"os"
)

func isColorEnabled(out *os.File, isNoColor bool) bool {
	if isNoColor {
		return false
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	stat, err := out.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}
