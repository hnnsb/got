package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func isRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// findRepos returns root (if a repo) plus its immediate child dirs that are repos.
func findRepos(root string) ([]string, error) {
	var repos []string
	if isRepo(root) {
		repos = append(repos, root)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		d := filepath.Join(root, e.Name())
		if e.IsDir() && isRepo(d) {
			repos = append(repos, d)
		}
	}
	return repos, nil
}

// git runs git in dir and returns trimmed combined output.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
