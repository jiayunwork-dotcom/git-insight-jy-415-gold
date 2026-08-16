package report

import (
	"strings"
	"testing"

	"git-insight/internal/stats"
)

func TestRenderText(t *testing.T) {
	cs := []stats.Contributor{{Author: "Alice", Commits: 2, Insertions: 15, Deletions: 3, FilesChanged: 4}}
	out := RenderText(cs, 34, 3)
	if !strings.Contains(out, "Alice") || !strings.Contains(out, "Total commits: 3") {
		t.Fatalf("report missing content: %s", out)
	}
}
