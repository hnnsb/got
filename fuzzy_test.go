package main

import (
	"reflect"
	"testing"
)

func TestFuzzy(t *testing.T) {
	items := []string{"main", "feature/1234-login", "bugfix/1234", "feature/4321-x", "fix/12-34"}
	got := fuzzy("1234", items)
	want := []string{"bugfix/1234", "feature/1234-login"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// no substring hit -> scattered fallback
	if got := fuzzy("f12", items); len(got) == 0 {
		t.Fatal("expected subsequence fallback")
	}
	if len(fuzzy("zzz", items)) != 0 {
		t.Fatal("expected no match")
	}
	// exact name (case-sensitive) wins over longer substring hits
	dev := []string{"develop", "develop-x", "feature/develop", "Develop2"}
	if got := fuzzy("develop", dev); !reflect.DeepEqual(got, []string{"develop"}) {
		t.Fatalf("exact: got %v", got)
	}
	if got := fuzzy("Develop", dev); len(got) == 1 && got[0] == "Develop" {
		t.Fatal("exact match must be case-sensitive")
	}
}
