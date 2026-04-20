package report

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/adammilligan/gocovreport/internal/coverprofile"
)

type FileReport struct {
	File string

	TotalStmts   int
	CoveredStmts int

	TotalFuncs   int
	CoveredFuncs int

	UncoveredLineRanges []LineRange
}

type LineRange struct {
	Start int
	End   int
}

func (r LineRange) String() string {
	if r.Start == r.End {
		return fmt.Sprintf("%d", r.Start)
	}
	return fmt.Sprintf("%d-%d", r.Start, r.End)
}

type Summary struct {
	Files []FileReport

	TotalStmts   int
	CoveredStmts int

	TotalFuncs   int
	CoveredFuncs int
}

type BuildOptions struct {
	BaseDir string
}

func BuildSummary(profile coverprofile.Profile, options BuildOptions) Summary {
	fileMap := make(map[string]*FileReport, 64)
	blocksByFile := make(map[string][]coverprofile.Block, 64)

	for _, b := range profile.Blocks {
		fr := fileMap[b.File]
		if fr == nil {
			fr = &FileReport{File: b.File}
			fileMap[b.File] = fr
		}

		blocksByFile[b.File] = append(blocksByFile[b.File], b)

		fr.TotalStmts += b.NumStmts
		if b.Count > 0 {
			fr.CoveredStmts += b.NumStmts
		} else {
			fr.UncoveredLineRanges = append(fr.UncoveredLineRanges, LineRange{
				Start: b.Start.Line,
				End:   b.End.Line,
			})
		}
	}

	files := make([]FileReport, 0, len(fileMap))
	for _, fr := range fileMap {
		fr.UncoveredLineRanges = mergeLineRanges(fr.UncoveredLineRanges)
		fr.TotalFuncs, fr.CoveredFuncs = computeFuncCoverage(
			resolveFilePath(options.BaseDir, fr.File),
			blocksByFile[fr.File],
		)
		files = append(files, *fr)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].File < files[j].File })

	summary := Summary{Files: files}
	for _, fr := range files {
		summary.TotalStmts += fr.TotalStmts
		summary.CoveredStmts += fr.CoveredStmts
		summary.TotalFuncs += fr.TotalFuncs
		summary.CoveredFuncs += fr.CoveredFuncs
	}
	return summary
}

func resolveFilePath(baseDir string, file string) string {
	if filepath.IsAbs(file) {
		return file
	}
	if baseDir == "" {
		return file
	}
	return filepath.Join(baseDir, file)
}

func mergeLineRanges(ranges []LineRange) []LineRange {
	if len(ranges) == 0 {
		return nil
	}
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].Start != ranges[j].Start {
			return ranges[i].Start < ranges[j].Start
		}
		return ranges[i].End < ranges[j].End
	})

	merged := make([]LineRange, 0, len(ranges))
	current := ranges[0]
	for i := 1; i < len(ranges); i++ {
		next := ranges[i]
		if next.Start <= current.End+1 {
			if next.End > current.End {
				current.End = next.End
			}
			continue
		}
		merged = append(merged, current)
		current = next
	}
	merged = append(merged, current)
	return merged
}

type TableOptions struct {
	Writer io.Writer
	Color  bool
}

func PrintVitestLikeTable(summary Summary, options TableOptions) error {
	w := options.Writer
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	header := []string{"File", "% Stmts", "% Branch", "% Funcs", "% Lines", "Uncovered Line #s"}

	rows := make([]tableRow, 0, len(summary.Files)+1)
	rows = append(rows, buildAllFilesRow(summary))
	for _, fr := range summary.Files {
		rows = append(rows, buildFileRow(fr))
	}

	rawRows := make([][]string, 0, len(rows))
	for _, r := range rows {
		rawRows = append(rawRows, r.Cells)
	}
	widths := computeColumnWidths(append([][]string{header}, rawRows...))

	fmt.Fprintln(w, "% Coverage report")
	writeSeparator(w, widths)
	writeRow(w, widths, header)
	writeSeparator(w, widths)
	for _, row := range rows {
		if options.Color {
			writeRowColored(w, widths, row.Cells, colorForPercent(row.Percent))
		} else {
			writeRow(w, widths, row.Cells)
		}
	}
	writeSeparator(w, widths)

	return nil
}

type tableRow struct {
	Cells   []string
	Percent float64
}

func buildAllFilesRow(summary Summary) tableRow {
	stmtsPct := percent(summary.CoveredStmts, summary.TotalStmts)
	linesPct := stmtsPct

	funcsPct := "N/A"
	if summary.TotalFuncs > 0 {
		funcsPct = percent(summary.CoveredFuncs, summary.TotalFuncs)
	}

	return tableRow{
		Cells: []string{
			"All files",
			stmtsPct,
			"N/A",
			funcsPct,
			linesPct,
			"",
		},
		Percent: mustParsePercent(stmtsPct),
	}
}

func buildFileRow(fr FileReport) tableRow {
	stmtsPct := percent(fr.CoveredStmts, fr.TotalStmts)
	linesPct := stmtsPct

	funcsPct := "N/A"
	if fr.TotalFuncs > 0 {
		funcsPct = percent(fr.CoveredFuncs, fr.TotalFuncs)
	}

	return tableRow{
		Cells: []string{
			shortenFileName(fr.File, 17),
			stmtsPct,
			"N/A",
			funcsPct,
			linesPct,
			formatLineRanges(fr.UncoveredLineRanges),
		},
		Percent: mustParsePercent(stmtsPct),
	}
}

func shortenFileName(name string, maxLen int) string {
	if maxLen <= 0 || len(name) <= maxLen {
		return name
	}
	if maxLen <= 3 {
		return name[:maxLen]
	}
	return "..." + name[len(name)-(maxLen-3):]
}

func formatLineRanges(ranges []LineRange) string {
	if len(ranges) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ranges))
	for _, r := range ranges {
		parts = append(parts, r.String())
	}
	return strings.Join(parts, ",")
}

func percent(covered int, total int) string {
	if total <= 0 {
		return "100"
	}
	return fmt.Sprintf("%.2f", (float64(covered)/float64(total))*100)
}

func mustParsePercent(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

func computeColumnWidths(table [][]string) []int {
	if len(table) == 0 {
		return nil
	}
	widths := make([]int, len(table[0]))
	for _, row := range table {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	return widths
}

func writeSeparator(w io.Writer, widths []int) {
	// e.g. -------------------|---------|...
	for i, width := range widths {
		if i > 0 {
			fmt.Fprint(w, "|")
		}
		fmt.Fprint(w, strings.Repeat("-", width+2))
	}
	fmt.Fprintln(w)
}

func writeRow(w io.Writer, widths []int, row []string) {
	for i, width := range widths {
		if i > 0 {
			fmt.Fprint(w, "|")
		}
		cell := ""
		if i < len(row) {
			cell = row[i]
		}
		fmt.Fprintf(w, " %-*s ", width, cell)
	}
	fmt.Fprintln(w)
}

func writeRowColored(w io.Writer, widths []int, row []string, color ansiColor) {
	if color.Prefix != "" {
		fmt.Fprint(w, color.Prefix)
	}
	writeRow(w, widths, row)
	if color.Suffix != "" {
		fmt.Fprint(w, color.Suffix)
	}
}

type ansiColor struct {
	Prefix string
	Suffix string
}

func colorForPercent(p float64) ansiColor {
	// >=80 green, 60-80 light green, 40-60 yellow, 20-40 orange, <20 red
	// - green: 32
	// - light green: 92 (bright green)
	// - yellow: 33
	// - orange: 38;5;208 (256-color)
	// - red: 31
	switch {
	case p >= 80:
		return wrapAnsi("\x1b[32m")
	case p >= 60:
		return wrapAnsi("\x1b[92m")
	case p >= 40:
		return wrapAnsi("\x1b[33m")
	case p >= 20:
		return wrapAnsi("\x1b[38;5;208m")
	default:
		return wrapAnsi("\x1b[31m")
	}
}

func wrapAnsi(prefix string) ansiColor {
	return ansiColor{Prefix: prefix, Suffix: "\x1b[0m"}
}
