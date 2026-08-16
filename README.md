# git-insight

A small, dependency-free CLI that turns a line-oriented git-log export into a
contributor activity report. It is meant to be fed the output of
`git log --pretty=format:...` (one record per line) and prints per-author
commit counts, churn, and a top-contributor ranking.

## Input format

One record per line, pipe-separated:

```
<hash>|<author>|<email>|<date ISO8601>|<files>|<insertions>|<deletions>|<message>
```

Example:

```
abc123|Alice|alice@example.com|2024-01-01T10:00:00Z|3|10|2|init project
```

## Usage

```bash
# from a file
git-insight -input example/sample.log

# from a pipeline
git log --pretty=format:'%H|%an|%ae|%aI|%n|%i|%d|%s' | git-insight

# top 3 contributors
git-insight -input example/sample.log -top 3
```

Bad input (wrong field count, unparseable date/numbers, empty stream) exits
with a non-zero status and a clear message on stderr — it never panics.

## Layout

- `internal/parser` — record parsing (returns `error` on malformed input)
- `internal/stats`  — contributor aggregation, ranking, churn, date filtering
- `internal/report` — text rendering
