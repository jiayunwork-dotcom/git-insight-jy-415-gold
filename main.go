package main

import (
	"flag"
	"fmt"
	"os"

	"git-insight/internal/parser"
	"git-insight/internal/report"
	"git-insight/internal/stats"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "git-insight:", err)
		os.Exit(2)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("git-insight", flag.ContinueOnError)
	input := fs.String("input", "", "path to git log export (default stdin)")
	top := fs.Int("top", 0, "show top N contributors (0=all)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var r *os.File
	if *input == "" {
		r = os.Stdin
	} else {
		f, err := os.Open(*input)
		if err != nil {
			return fmt.Errorf("open input: %w", err)
		}
		defer f.Close()
		r = f
	}
	commits, err := parser.ParseLog(r)
	if err != nil {
		return fmt.Errorf("parse log: %w", err)
	}
	if len(commits) == 0 {
		return fmt.Errorf("no commits parsed")
	}
	topC := stats.TopContributors(commits, *top)
	churn := stats.TotalChurn(commits)
	fmt.Print(report.RenderText(topC, churn, len(commits)))
	return nil
}
