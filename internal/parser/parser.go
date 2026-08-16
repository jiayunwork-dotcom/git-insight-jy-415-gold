package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// Commit is a single parsed git-log record.
type Commit struct {
	Hash         string
	Author       string
	Email        string
	Date         time.Time
	FilesChanged int
	Insertions   int
	Deletions    int
	Message      string
}

const layout = "2006-01-02T15:04:05Z07:00"

// ParseLog reads newline-delimited commit records.
// Each non-empty line must be: hash|author|email|date|files|ins|del|message
func ParseLog(r io.Reader) ([]Commit, error) {
	var commits []Commit
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		c, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		commits = append(commits, c)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return commits, nil
}

func parseLine(line string) (Commit, error) {
	parts := strings.Split(line, "|")
	if len(parts) != 8 {
		return Commit{}, fmt.Errorf("expected 8 fields, got %d", len(parts))
	}
	date, err := time.Parse(layout, strings.TrimSpace(parts[3]))
	if err != nil {
		return Commit{}, fmt.Errorf("invalid date %q: %v", parts[3], err)
	}
	files, err := strconv.Atoi(strings.TrimSpace(parts[4]))
	if err != nil {
		return Commit{}, fmt.Errorf("invalid files %q: %v", parts[4], err)
	}
	ins, err := strconv.Atoi(strings.TrimSpace(parts[5]))
	if err != nil {
		return Commit{}, fmt.Errorf("invalid insertions %q: %v", parts[5], err)
	}
	del, err := strconv.Atoi(strings.TrimSpace(parts[6]))
	if err != nil {
		return Commit{}, fmt.Errorf("invalid deletions %q: %v", parts[6], err)
	}
	return Commit{
		Hash:         strings.TrimSpace(parts[0]),
		Author:       strings.TrimSpace(parts[1]),
		Email:        strings.TrimSpace(parts[2]),
		Date:         date,
		FilesChanged: files,
		Insertions:   ins,
		Deletions:    del,
		Message:      strings.TrimSpace(parts[7]),
	}, nil
}
