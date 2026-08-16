package report

import (
	"fmt"
	"strings"

	"git-insight/internal/stats"
)

// RenderText produces a human-readable contribution report.
func RenderText(contributors []stats.Contributor, churn int, total int) string {
	var b strings.Builder
	b.WriteString("# Git Insight Report\n\n")
	b.WriteString(fmt.Sprintf("Total commits: %d\n", total))
	b.WriteString(fmt.Sprintf("Total churn:   %d\n\n", churn))
	b.WriteString("Contributors:\n")
	for _, c := range contributors {
		b.WriteString(fmt.Sprintf("- %s: %d commits, +%d/-%d lines, %d files\n",
			c.Author, c.Commits, c.Insertions, c.Deletions, c.FilesChanged))
	}
	return b.String()
}
