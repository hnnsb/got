package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const maxMatches = 10

func runSwitch(args []string) error {
	const usage = "usage: got switch [-c|--create] [<repo>/]<query>"
	fs := flag.NewFlagSet("switch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var create bool
	fs.BoolVar(&create, "c", false, "")
	fs.BoolVar(&create, "create", false, "")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		return fmt.Errorf("%s", usage)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	dir, query := cwd, fs.Arg(0)
	// Branch names contain "/", so only treat the prefix as a repo if such a sub-repo exists.
	if repo, rest, ok := strings.Cut(query, "/"); ok && isRepo(filepath.Join(cwd, repo)) {
		dir, query = filepath.Join(cwd, repo), rest
	}
	if !isRepo(dir) {
		return fmt.Errorf("%s is not a git repo; use got switch <repo>/<query>", dir)
	}

	if create { // literal name, no fuzzy search; git refuses if the branch exists
		out, err := git(dir, "switch", "-c", query)
		fmt.Println(out)
		return err
	}

	refs, err := git(dir, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return fmt.Errorf("%s", refs)
	}
	seen := map[string]bool{}
	var branches []string
	for r := range strings.FieldsSeq(refs) {
		b := strings.TrimPrefix(strings.TrimPrefix(r, "refs/heads/"), "refs/remotes/origin/")
		if b == "HEAD" || seen[b] {
			continue
		}
		seen[b] = true
		branches = append(branches, b)
	}

	matches := fuzzy(query, branches)
	if len(matches) > maxMatches {
		fmt.Printf("showing top %d of %d matches, refine the query to narrow\n", maxMatches, len(matches))
		matches = matches[:maxMatches]
	}
	var pick string
	switch len(matches) {
	case 0:
		return fmt.Errorf("no branch matches %q in %s", query, filepath.Base(dir))
	case 1:
		pick = matches[0]
	default:
		if pick, err = choose(matches); err != nil {
			return err
		}
	}
	out, err := git(dir, "switch", pick) // DWIM creates a tracking branch for remote-only names
	fmt.Println(out)
	return err
}

func choose(opts []string) (string, error) {
	for i, o := range opts {
		fmt.Printf("%3d) %s\n", i+1, o)
	}
	fmt.Print("select [1]: ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return opts[0], nil
	}
	n, err := strconv.Atoi(line)
	if err != nil || n < 1 || n > len(opts) {
		return "", fmt.Errorf("invalid selection %q", line)
	}
	return opts[n-1], nil
}
