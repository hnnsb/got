package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// runStatus prints one line per repo: branch, dirty/clean, ahead/behind. Local only, no network.
func runStatus(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("status takes no arguments")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	repos, err := findRepos(root)
	if err != nil {
		return err
	}
	if len(repos) == 0 {
		return fmt.Errorf("no repos found in %s", root)
	}

	lines := make([]string, len(repos))
	names := make([]string, len(repos))
	branches := make([]string, len(repos))
	dirty := make([]bool, len(repos))
	width, bwidth := 0, 0
	var wg sync.WaitGroup
	for i, r := range repos {
		names[i] = filepath.Base(r)
		if r == root {
			names[i] = "."
		}
		wg.Go(func() {
			out, err := git(r, "status", "--porcelain=v2", "--branch")
			if err != nil {
				branches[i], lines[i], dirty[i] = "?", out, true
				return
			}
			var changes, ahead, behind int
			branches[i], changes, ahead, behind = parseStatus(out)
			dirty[i] = changes > 0
			lines[i] = statusSummary(changes, ahead, behind)
		})
	}
	wg.Wait()
	for i := range repos {
		width = max(width, len(names[i]))
		bwidth = max(bwidth, len(branches[i]))
	}
	for i := range repos {
		mark, color := "✔", green
		if dirty[i] {
			mark, color = "✘", red
		}
		fmt.Printf("%s %-*s  %s  %s\n", paint(color, mark), width, names[i], paint(dim, fmt.Sprintf("%-*s", bwidth, branches[i])), lines[i])
	}
	return nil
}

// parseStatus reads `git status --porcelain=v2 --branch` output.
// ahead/behind are 0 when there is no upstream.
func parseStatus(out string) (branch string, changes, ahead, behind int) {
	for l := range strings.SplitSeq(out, "\n") {
		switch {
		case strings.HasPrefix(l, "# branch.head "):
			branch = strings.TrimPrefix(l, "# branch.head ")
		case strings.HasPrefix(l, "# branch.ab "):
			fmt.Sscanf(strings.TrimPrefix(l, "# branch.ab "), "+%d -%d", &ahead, &behind)
		case l != "" && !strings.HasPrefix(l, "#"):
			changes++
		}
	}
	return
}

func statusSummary(changes, ahead, behind int) string {
	parts := []string{"clean"}
	if changes > 0 {
		parts[0] = strconv.Itoa(changes) + " changed"
	}
	if ahead > 0 {
		parts = append(parts, fmt.Sprintf("↑%d", ahead))
	}
	if behind > 0 {
		parts = append(parts, fmt.Sprintf("↓%d", behind))
	}
	return strings.Join(parts, "  ")
}
