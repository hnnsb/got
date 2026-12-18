package main

import (
	"fmt"
	"os"
)

// set at release build via -ldflags "-X main.version=..."
var version = "dev"

const usage = `got - multi-repo helper

usage:
  got pull [--default]                      pull root repo and all sub-repos (--default also updates the default branch)
  got status                                one line per repo: branch, changes, ahead/behind (no network)
  got switch [<option>] [<repo>/]<query>    fuzzy switch branch in current repo
      --c, --create                           create branch and switch
  got version                               print version`

func main() {
	if len(os.Args) < 2 {
		fmt.Println(usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "pull":
		err = runPull(os.Args[2:])
	case "status":
		err = runStatus(os.Args[2:])
	case "switch":
		err = runSwitch(os.Args[2:])
	case "version", "--version":
		fmt.Println(version)
	default:
		fmt.Println(usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "got:", err)
		os.Exit(1)
	}
}
