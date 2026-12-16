package main

import "testing"

func TestParseStatus(t *testing.T) {
	out := "# branch.oid abc\n# branch.head feature/1\n# branch.upstream origin/feature/1\n# branch.ab +2 -1\n1 .M N... 100644 100644 100644 a b f.go\n? new.txt"
	b, c, a, bh := parseStatus(out)
	if b != "feature/1" || c != 2 || a != 2 || bh != 1 {
		t.Fatalf("got %q %d %d %d", b, c, a, bh)
	}
	if s := statusSummary(c, a, bh); s != "2 changed  ↑2  ↓1" {
		t.Fatalf("summary %q", s)
	}
	b, c, a, bh = parseStatus("# branch.head main")
	if b != "main" || c != 0 || a != 0 || bh != 0 || statusSummary(c, a, bh) != "clean" {
		t.Fatal("no-upstream clean case")
	}
}
