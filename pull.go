package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func runPull(args []string) error {
	fs := flag.NewFlagSet("pull", flag.ExitOnError)
	def := fs.Bool("default", false, "also update the default branch (origin/HEAD) when not checked out")
	fs.Parse(args)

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

	out := make([]string, len(repos))
	failed := make([]bool, len(repos))
	var wg sync.WaitGroup
	for i, r := range repos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i], failed[i] = pullRepo(r, *def)
		}()
	}
	wg.Wait()

	n := 0
	for i, r := range repos {
		name := filepath.Base(r)
		if r == root {
			name = "."
		}
		mark := "ok  "
		if failed[i] {
			mark = "FAIL"
			n++
		}
		fmt.Printf("[%s] %s\n%s\n", mark, name, out[i])
	}
	if n > 0 {
		return fmt.Errorf("%d repo(s) failed", n)
	}
	return nil
}

func pullRepo(dir string, withDefault bool) (string, bool) {
	var log []string
	res, err := git(dir, "pull", "--ff-only")
	log = append(log, res)
	if err != nil {
		return strings.Join(log, "\n"), true
	}
	if !withDefault {
		return strings.Join(log, "\n"), false
	}
	ref, err := git(dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		log = append(log, "default branch unknown (origin/HEAD unset; try: git remote set-head origin -a)")
		return strings.Join(log, "\n"), true
	}
	def := strings.TrimPrefix(ref, "origin/")
	cur, _ := git(dir, "branch", "--show-current")
	if cur == def {
		return strings.Join(log, "\n"), false
	}
	res, err = git(dir, "fetch", "origin", def+":"+def)
	log = append(log, fmt.Sprintf("default %s: %s", def, res))
	return strings.Join(log, "\n"), err != nil
}
