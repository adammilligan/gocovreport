package report

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/adammilligan/gocovreport/internal/coverprofile"
)

type funcRange struct {
	StartLine int
	EndLine   int
}

func computeFuncCoverage(filePath string, blocks []coverprofile.Block) (int, int) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, nil, 0)
	if err != nil {
		return 0, 0
	}

	funcs := make([]funcRange, 0, 32)
	ast.Inspect(f, func(n ast.Node) bool {
		fd, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}
		if fd.Body == nil {
			return true
		}

		start := fset.Position(fd.Pos()).Line
		end := fset.Position(fd.End()).Line
		if start <= 0 || end <= 0 {
			return true
		}
		funcs = append(funcs, funcRange{StartLine: start, EndLine: end})
		return true
	})

	total := len(funcs)
	if total == 0 {
		return 0, 0
	}

	covered := 0
	for _, fr := range funcs {
		if isAnyBlockCoveredInRange(blocks, fr.StartLine, fr.EndLine) {
			covered++
		}
	}

	return total, covered
}

func isAnyBlockCoveredInRange(blocks []coverprofile.Block, startLine int, endLine int) bool {
	for _, b := range blocks {
		if b.Count <= 0 {
			continue
		}
		if isLineRangesOverlap(b.Start.Line, b.End.Line, startLine, endLine) {
			return true
		}
	}
	return false
}

func isLineRangesOverlap(aStart int, aEnd int, bStart int, bEnd int) bool {
	if aStart > aEnd {
		aStart, aEnd = aEnd, aStart
	}
	if bStart > bEnd {
		bStart, bEnd = bEnd, bStart
	}
	return aStart <= bEnd && bStart <= aEnd
}
