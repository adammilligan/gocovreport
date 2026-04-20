package coverprofile

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Mode string

const (
	ModeSet    Mode = "set"
	ModeCount  Mode = "count"
	ModeAtomic Mode = "atomic"
)

type Position struct {
	Line int
	Col  int
}

type Block struct {
	File     string
	Start    Position
	End      Position
	NumStmts int
	Count    int
}

type Profile struct {
	Mode   Mode
	Blocks []Block
}

func Parse(r io.Reader) (Profile, error) {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return Profile{}, err
		}
		return Profile{}, errors.New("empty coverprofile")
	}

	firstLine := strings.TrimSpace(scanner.Text())
	if !strings.HasPrefix(firstLine, "mode:") {
		return Profile{}, fmt.Errorf("unexpected first line: %q", firstLine)
	}
	mode := strings.TrimSpace(strings.TrimPrefix(firstLine, "mode:"))
	profile := Profile{Mode: Mode(mode)}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		block, err := parseBlockLine(line)
		if err != nil {
			return Profile{}, err
		}
		profile.Blocks = append(profile.Blocks, block)
	}
	if err := scanner.Err(); err != nil {
		return Profile{}, err
	}

	return profile, nil
}

func parseBlockLine(line string) (Block, error) {
	// Формат:
	// file.go:startLine.startCol,endLine.endCol numStmts count
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return Block{}, fmt.Errorf("unexpected coverprofile line format: %q", line)
	}
	loc := parts[0]
	numStmtsStr := parts[1]
	countStr := parts[2]

	filePart, rangePart, ok := strings.Cut(loc, ":")
	if !ok {
		return Block{}, fmt.Errorf("unexpected location format: %q", loc)
	}
	startPart, endPart, ok := strings.Cut(rangePart, ",")
	if !ok {
		return Block{}, fmt.Errorf("unexpected range format: %q", rangePart)
	}

	start, err := parsePosition(startPart)
	if err != nil {
		return Block{}, fmt.Errorf("failed to parse start: %w", err)
	}
	end, err := parsePosition(endPart)
	if err != nil {
		return Block{}, fmt.Errorf("failed to parse end: %w", err)
	}

	numStmts, err := strconv.Atoi(numStmtsStr)
	if err != nil {
		return Block{}, fmt.Errorf("failed to parse numStmts: %w", err)
	}
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return Block{}, fmt.Errorf("failed to parse count: %w", err)
	}

	return Block{
		File:     filePart,
		Start:    start,
		End:      end,
		NumStmts: numStmts,
		Count:    count,
	}, nil
}

func parsePosition(s string) (Position, error) {
	lineStr, colStr, ok := strings.Cut(s, ".")
	if !ok {
		return Position{}, fmt.Errorf("unexpected position format: %q", s)
	}
	line, err := strconv.Atoi(lineStr)
	if err != nil {
		return Position{}, err
	}
	col, err := strconv.Atoi(colStr)
	if err != nil {
		return Position{}, err
	}
	return Position{Line: line, Col: col}, nil
}
