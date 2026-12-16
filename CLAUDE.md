# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`got`: Go CLI that runs git across a directory of repos (root repo if any, plus immediate subdirs containing `.git`). Standard library only, no dependencies; shells out to the installed `git`. See README.md for user-facing behavior.

## Commands

```sh
go vet ./...
go test ./...
go test -run TestName ./...      # single test
go build -o got.exe .
goreleaser release --snapshot --clean   # preview release build
```

## Architecture

Flat `package main`, one file per concern:

- `main.go`: subcommand dispatch via `os.Args`; `version` is set by goreleaser ldflags (`-X main.version`).
- `repos.go`: `findRepos` (root + immediate children only, no recursion) and `git(dir, args...)` wrapper returning trimmed *combined* stdout+stderr. Every git call goes through it.
- `pull.go`: parallel `git pull --ff-only` capped by `--jobs`; `gitRetry` retries transient SSH connection errors (`isTransient`) with backoff. Output is one summary line per repo; raw git output only for failures. Exit 1 if any repo failed.
- `switch.go` + `fuzzy.go`: branch search over local + `origin` branches; substring matches rank above subsequence matches, capped at 10. `<repo>/query` is treated as a sub-repo prefix only if that directory exists (so `feature/123` still works).

Running inside a sub-repo, `got` sees only that repo.

## Conventions

- Commits on `main` must be Conventional Commits (`feat|fix|perf|refactor(scope): summary`); goreleaser builds release notes from them (`.goreleaser.yaml` filters). Write summaries for release-note readers. Feature-branch commits are free-form; the merge/squash commit carries the message. Details in CONTRIBUTING.md.
- Release: push tag `vX.Y.Z`; `.github/workflows/release.yml` publishes.
