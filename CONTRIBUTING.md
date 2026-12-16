# Contributing

## Build and test

```sh
go vet ./...
go test ./...
go build -o got.exe .
```

| file | purpose |
|---|---|
| `main.go` | subcommand dispatch |
| `repos.go` | repo discovery, `git` wrapper |
| `pull.go` | `pull`, concurrency cap, retry, output |
| `switch.go` | `switch`, branch listing, selection |
| `fuzzy.go` | branch matching |

## Commit convention

Release notes are generated from commit messages on `main` using
[Conventional Commits](https://www.conventionalcommits.org/). Format:

```
<type>(<optional scope>): <summary>
```

| Type | Use for | In release notes |
|---|---|---|
| `feat` | new or changed user-visible behavior | Features |
| `fix` | bug fix | Fixes |
| `perf` | performance improvement | Other |
| `refactor` | code change with no behavior change | Other |
| `docs`, `test`, `chore`, `ci`, `build` | everything else | omitted |

Append `!` for a breaking change (`feat(switch)!: rename --all to -a`); it is
listed under "Breaking changes".

Write the summary for a user reading the release notes, not for a developer
reading the diff: `feat(switch): show only the top 10 matches`, not
`add limit constant`.

## Feature branches

Commits on a feature branch are free-form (`wip`, `fix typo`, `try top-k`).
Only what lands on `main` counts. Pick one of:

- **Merge commit (default):** merge with `git merge --no-ff` (or GitHub's
  "Create a merge commit") and write the conventional message as the merge
  commit message. The branch commits are not in the release notes, because
  they do not match the convention filter.
- **Squash merge:** the squash commit message is the conventional message.
- **Rebase / fast-forward:** every branch commit lands on `main`, so each one
  must itself be conventional. Avoid unless the history is already clean.

One merge, one line in the release notes. A feature that is built and then
tuned over several merges in the same release shows up once per merge; edit the
GitHub release text afterwards if that reads noisily.

Commits made directly on `main` must be conventional themselves.

## Releasing

Versions are picked by hand (`vMAJOR.MINOR.PATCH`). Tagging runs the release
workflow, which builds all platforms and publishes the GitHub release with the
generated notes:

```sh
git tag v0.2.0
git push origin v0.2.0
```

Preview locally with `goreleaser release --snapshot --clean`.
