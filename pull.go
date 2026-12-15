package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type result struct {
	branch  string
	summary string // short one-liner
	detail  string // raw git output, shown only on failure
	failed  bool
}

func runPull(args []string) error {
	fs := flag.NewFlagSet("pull", flag.ExitOnError)
	def := fs.Bool("default", false, "also update the default branch (origin/HEAD) when not checked out")
	jobs := fs.Int("jobs", 4, "max repos pulled concurrently (server may reject bursts of SSH connections)")
	fs.Parse(args)
	if *jobs < 1 {
		return fmt.Errorf("--jobs must be >= 1")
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

	res := make([]result, len(repos))
	var wg sync.WaitGroup
	sem := make(chan struct{}, *jobs)
	for i, r := range repos {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			res[i] = pullRepo(r, *def)
		})
	}
	wg.Wait()

	width := 0
	names := make([]string, len(repos))
	for i, r := range repos {
		names[i] = filepath.Base(r)
		if r == root {
			names[i] = "."
		}
		width = max(width, len(names[i]))
	}

	failed := 0
	for i, r := range res {
		mark, color := "✔", green
		if r.failed {
			mark, color, failed = "✘", red, failed+1
		}
		fmt.Printf("%s %-*s  %s  %s\n", paint(color, mark), width, names[i], paint(dim, fmt.Sprintf("%-14s", r.branch)), r.summary)
	}
	for i, r := range res {
		if r.failed {
			fmt.Printf("\n%s\n%s\n", paint(red, "── "+names[i]+" ──"), indent(r.detail))
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d repo(s) failed", failed, len(repos))
	}
	return nil
}

func pullRepo(dir string, withDefault bool) result {
	r := result{}
	r.branch, _ = git(dir, "branch", "--show-current")
	if r.branch == "" {
		r.branch = "(detached)"
	}
	before, _ := git(dir, "rev-parse", "HEAD")
	out, err := gitRetry(dir, "pull", "--ff-only")
	if err != nil {
		r.failed, r.detail, r.summary = true, out, "pull failed"
		return r
	}
	r.summary = "up to date"
	if after, _ := git(dir, "rev-parse", "HEAD"); after != before && before != "" {
		n, _ := git(dir, "rev-list", "--count", before+".."+after)
		stat, _ := git(dir, "diff", "--shortstat", before, after)
		r.summary = fmt.Sprintf("%s commit(s), %s", n, strings.TrimSpace(stat))
	}
	if !withDefault {
		return r
	}
	ref, err := git(dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		r.failed, r.summary = true, "default branch unknown"
		r.detail = "origin/HEAD unset; try: git remote set-head origin -a"
		return r
	}
	def := strings.TrimPrefix(ref, "origin/")
	if def == r.branch {
		return r
	}
	old, _ := git(dir, "rev-parse", "refs/heads/"+def)
	if out, err := gitRetry(dir, "fetch", "origin", def+":"+def); err != nil {
		r.failed, r.summary, r.detail = true, "updating "+def+" failed", out
	} else if now, _ := git(dir, "rev-parse", "refs/heads/"+def); now != old {
		r.summary += ", " + def + " updated"
	}
	return r
}

// isTransient reports SSH connection-level failures worth retrying (server dropped us, e.g. connection limit).
func isTransient(out string) bool {
	for _, s := range []string{"kex_exchange_identification", "Connection reset", "Connection closed by", "Connection timed out"} {
		if strings.Contains(out, s) {
			return true
		}
	}
	return false
}

// gitRetry runs git, retrying with backoff (1s, 2s) on transient connection errors.
func gitRetry(dir string, args ...string) (string, error) {
	out, err := git(dir, args...)
	for wait := time.Second; err != nil && isTransient(out) && wait <= 2*time.Second; wait *= 2 {
		time.Sleep(wait)
		out, err = git(dir, args...)
	}
	return out, err
}

const (
	green = "32"
	red   = "31"
	dim   = "90"
)

var useColor = func() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0 && os.Getenv("NO_COLOR") == ""
}()

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
