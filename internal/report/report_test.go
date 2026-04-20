package report

import (
	"strings"
	"testing"

	"github.com/adammilligan/gocovreport/internal/coverprofile"
	"github.com/stretchr/testify/require"
)

func TestBuildSummary_MergesUncoveredLineRanges(t *testing.T) {
	profile := coverprofile.Profile{
		Mode: coverprofile.ModeSet,
		Blocks: []coverprofile.Block{
			{
				File:     "a.go",
				Start:    coverprofile.Position{Line: 10, Col: 1},
				End:      coverprofile.Position{Line: 12, Col: 1},
				NumStmts: 1,
				Count:    0,
			},
			{
				File:     "a.go",
				Start:    coverprofile.Position{Line: 13, Col: 1},
				End:      coverprofile.Position{Line: 13, Col: 10},
				NumStmts: 1,
				Count:    0,
			},
			{
				File:     "a.go",
				Start:    coverprofile.Position{Line: 20, Col: 1},
				End:      coverprofile.Position{Line: 20, Col: 10},
				NumStmts: 1,
				Count:    1,
			},
		},
	}

	summary := BuildSummary(profile, BuildOptions{})
	require.Len(t, summary.Files, 1)
	require.Equal(t, "a.go", summary.Files[0].File)
	require.Equal(t, []LineRange{{Start: 10, End: 13}}, summary.Files[0].UncoveredLineRanges)
}

func TestPrintVitestLikeTable_ContainsHeaders(t *testing.T) {
	summary := Summary{
		Files: []FileReport{
			{
				File:                "a.go",
				TotalStmts:          10,
				CoveredStmts:        5,
				UncoveredLineRanges: []LineRange{{Start: 3, End: 4}},
				TotalFuncs:          2,
				CoveredFuncs:        1,
			},
		},
		TotalStmts:   10,
		CoveredStmts: 5,
		TotalFuncs:   2,
		CoveredFuncs: 1,
	}

	var sb strings.Builder
	err := PrintVitestLikeTable(summary, TableOptions{Writer: &sb})
	require.NoError(t, err)
	require.Contains(t, sb.String(), "Uncovered Line #s")
	require.Contains(t, sb.String(), "All files")
}
