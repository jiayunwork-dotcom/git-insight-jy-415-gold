package stats

import (
	"testing"
	"time"

	"git-insight/internal/parser"
)

func sample() []parser.Commit {
	return []parser.Commit{
		{Author: "Alice", Insertions: 10, Deletions: 2, FilesChanged: 3, Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Author: "Alice", Insertions: 5, Deletions: 1, FilesChanged: 1, Date: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)},
		{Author: "Bob", Insertions: 8, Deletions: 8, FilesChanged: 2, Date: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func TestContributorStats(t *testing.T) {
	m := ContributorStats(sample())
	if len(m) != 2 {
		t.Fatalf("want 2 contributors, got %d", len(m))
	}
	a := m["Alice"]
	if a == nil || a.Commits != 2 || a.Insertions != 15 {
		t.Fatalf("alice stats wrong: %+v", a)
	}
}

func TestTopContributors(t *testing.T) {
	top := TopContributors(sample(), 1)
	if len(top) != 1 || top[0].Author != "Alice" {
		t.Fatalf("top1 want Alice, got %+v", top)
	}
	all := TopContributors(sample(), 0)
	if len(all) != 2 {
		t.Fatalf("want 2, got %d", len(all))
	}
}

func TestTotalChurn(t *testing.T) {
	if got := TotalChurn(sample()); got != 34 {
		t.Fatalf("want 34, got %d", got)
	}
}

func TestCommitsInRange(t *testing.T) {
	start := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	out := CommitsInRange(sample(), start, end)
	if len(out) != 2 {
		t.Fatalf("want 2 in range, got %d", len(out))
	}
}
