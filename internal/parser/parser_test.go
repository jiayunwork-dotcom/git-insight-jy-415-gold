package parser

import (
	"strings"
	"testing"
)

func TestParseLog_Valid(t *testing.T) {
	in := "abc123|Alice|alice@x.com|2024-01-01T10:00:00Z|3|10|2|init\n" +
		"def456|Bob|bob@x.com|2024-01-02T11:00:00Z|1|5|0|fix\n"
	cs, err := ParseLog(strings.NewReader(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 2 {
		t.Fatalf("want 2 commits, got %d", len(cs))
	}
	if cs[0].Author != "Alice" || cs[0].Insertions != 10 {
		t.Errorf("commit0 mismatch: %+v", cs[0])
	}
	if cs[1].Deletions != 0 {
		t.Errorf("commit1 deletions want 0 got %d", cs[1].Deletions)
	}
}

func TestParseLog_MalformedFields(t *testing.T) {
	_, err := ParseLog(strings.NewReader("short|line\n"))
	if err == nil {
		t.Fatal("expected error for malformed line")
	}
}

func TestParseLog_BadDate(t *testing.T) {
	_, err := ParseLog(strings.NewReader("abc|Alice|a@x|not-a-date|1|1|1|msg\n"))
	if err == nil {
		t.Fatal("expected error for bad date")
	}
}

func TestParseLog_Empty(t *testing.T) {
	cs, err := ParseLog(strings.NewReader(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 0 {
		t.Fatalf("want 0 commits, got %d", len(cs))
	}
}
