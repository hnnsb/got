# got

A small CLI for working with multi-repo applications and expanding your git experience. Think `git`, but aware of a directory that holds several repos.

Run `got` from a directory that contains your repos. It works with either layout:

```
root/            <- optional: root repo, other repos gitignored by it
├── .git
├── api/         <- own repo
│   └── .git
└── web/         <- own repo
    └── .git
```

The directory itself may be a repo (root repo) or a plain workspace folder; both work.

No submodules. Every repo is managed on its own; `got` just finds them (the directory itself if it is a repo, plus its immediate subdirectories that contain `.git`) and runs git across them. Run it from that directory; inside a sub-repo, `got` only sees that repo.

Standard library only, no dependencies. It shells out to your installed `git`, so credentials, SSH config and hooks behave exactly as in your normal workflow.

## Install

Requires Go 1.27+ and git on your `PATH`.

```sh
go install github.com/hnnsb/got@latest
```

Or download a prebuilt binary (Windows, Linux, macOS; amd64 and arm64) from the [Releases](https://github.com/hnnsb/got/releases) page and put it on your `PATH`.

Make sure `%GOPATH%\bin` (Windows) or `$GOPATH/bin` is on your `PATH`. To build from source, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Usage

Run `got` from the root directory.

### `got pull`

Pulls the root repo and all sub-repos in parallel (`git pull --ff-only`) and prints a one-line overview per repo. Raw git output is shown only for failures.

```
✔ .         main            up to date
✔ api       feature/1234    3 commit(s), 5 files changed, 40 insertions(+), 2 deletions(-)
✘ web       main            pull failed

── web ──
  <git's full error>
```

| flag | default | description |
|---|---|---|
| `--default` | off | Also fast-forward the default branch (from `origin/HEAD`) in repos where it isn't checked out |
| `--jobs N` | 4 | Max repos pulled concurrently |

Why `--jobs`: servers often reject bursts of simultaneous SSH connections (`kex_exchange_identification` errors). Pulls are capped, and connection-level failures are retried up to 2 times (1s, then 2s backoff). The exit code is 1 if any repo failed.

Colors are disabled when output is piped or `NO_COLOR` is set.

### `got status`

One line per repo: branch, changed-file count (staged, unstaged, untracked), and commits ahead (`↑`) / behind (`↓`) the upstream. Local only, no network, so it reflects the last fetch.

```
✔ .    main          clean
✘ api  feature/1234  2 changed  ↑1
✔ web  main          clean  ↓3
```

### `got switch <query>`

Fuzzy-switch branches. Searches local and `origin` branches (remote-only branches get a tracking branch).

```sh
got switch 1234          # in a repo: branch matching "1234"
got switch api/1234      # from root: branch matching "1234" in sub-repo "api"
got switch -c my-branch  # create "my-branch" (git switch -c); also api/my-branch
```

- `-c`/`--create` takes a literal name, no fuzzy search. It fails if the branch already exists.

- An exact (case-sensitive) branch name switches directly, even if longer names also contain it. Type more characters to reach those.
- One match switches directly. Several matches show a numbered list (Enter selects the first).
- Substring matches win over scattered-character matches, which are only a fallback. Results are capped at the top 10.
- `<repo>/` is treated as a sub-repo prefix only if that directory exists, so `feature/123` still works as a plain query.

## Ideas / not yet implemented

- `got switch -a <query>`: switch every repo that has a matching branch
- `got clean`: delete local branches whose remote is gone, keeping anything with unpushed commits (squash-merge safe)
- Config files (global/project) with repo groups

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for building, project layout, the commit convention and releasing.

## License

[MIT](LICENSE)
