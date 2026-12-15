package main

import (
	"reflect"
	"testing"
)

func TestFuzzy(t *testing.T) {
	items := []string{"main", "feature/1234-login", "bugfix/1234", "feature/4321-x", "fix/12-34"}
	got := fuzzy("1234", items)
	want := []string{"bugfix/1234", "feature/1234-login", "fix/12-34"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if len(fuzzy("zzz", items)) != 0 {
		t.Fatal("expected no match")
	}
}
