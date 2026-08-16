package stats

import (
	"sort"
	"time"

	"git-insight/internal/parser"
)

// Contributor aggregates per-author metrics.
type Contributor struct {
	Author       string
	Commits      int
	Insertions   int
	Deletions    int
	FilesChanged int
}

// ContributorStats returns a map keyed by author.
func ContributorStats(commits []parser.Commit) map[string]*Contributor {
	m := make(map[string]*Contributor)
	for _, c := range commits {
		cs := m[c.Author]
		if cs == nil {
			cs = &Contributor{Author: c.Author}
			m[c.Author] = cs
		}
		cs.Commits++
		cs.Insertions += c.Insertions
		cs.Deletions += c.Deletions
		cs.FilesChanged += c.FilesChanged
	}
	return m
}

// TopContributors ranks authors by commit count (ties broken by name).
// When n > 0 only the first n are returned.
func TopContributors(commits []parser.Commit, n int) []Contributor {
	m := ContributorStats(commits)
	out := make([]Contributor, 0, len(m))
	for _, v := range m {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Commits != out[j].Commits {
			return out[i].Commits > out[j].Commits
		}
		return out[i].Author < out[j].Author
	})
	if n > 0 && n < len(out) {
		out = out[:n]
	}
	return out
}

// TotalChurn is the sum of insertions and deletions.
func TotalChurn(commits []parser.Commit) int {
	sum := 0
	for _, c := range commits {
		sum += c.Insertions + c.Deletions
	}
	return sum
}

// CommitsInRange returns commits whose date is within [start, end] inclusive.
func CommitsInRange(commits []parser.Commit, start, end time.Time) []parser.Commit {
	var out []parser.Commit
	for _, c := range commits {
		if c.Date.After(start) &&
			(c.Date.Before(end) || c.Date.Equal(end)) {
			out = append(out, c)
		}
	}
	return out
}
