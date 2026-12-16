package main

import (
	"slices"
	"sort"
	"strings"
)

// fuzzy returns items matching q (case-insensitive subsequence), best first:
// substring matches before scattered ones, then shorter, then alphabetical.
// An item equal to q (case-sensitive) wins outright and is returned alone.
func fuzzy(q string, items []string) []string {
	if slices.Contains(items, q) {
		return []string{q}
	}
	q = strings.ToLower(q)
	type hit struct {
		s      string
		substr bool
	}
	var hits []hit
	for _, it := range items {
		l := strings.ToLower(it)
		if strings.Contains(l, q) {
			hits = append(hits, hit{it, true})
		} else if isSubseq(q, l) {
			hits = append(hits, hit{it, false})
		}
	}
	// Scattered matches are only a fallback; they drown real hits on short queries.
	for _, h := range hits {
		if h.substr {
			kept := hits[:0]
			for _, h := range hits {
				if h.substr {
					kept = append(kept, h)
				}
			}
			hits = kept
			break
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.substr != b.substr {
			return a.substr
		}
		if len(a.s) != len(b.s) {
			return len(a.s) < len(b.s)
		}
		return a.s < b.s
	})
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.s
	}
	return out
}

func isSubseq(q, s string) bool {
	i := 0
	for _, c := range s {
		if i < len(q) && rune(q[i]) == c {
			i++
		}
	}
	return i == len(q)
}
