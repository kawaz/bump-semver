# bump-semver

> English | [日本語](./README-ja.md)

A CLI that reads, bumps, and compares the SemVer string in version-tracking files (`Cargo.toml`, `package.json`, `VERSION`, and so on). The file format is detected from the basename, so you never pass a regex (there is no `--pattern`-style flag). It also ships a family of `vcs` subcommands that let task runners such as justfile or Taskfile script routine steps (commit, push, tag push, moving a branch, ...) without caring whether the repository is git or jj, plus `vcs outdated`, which uses commit times to check whether derived files such as translations have fallen behind their source. There are five actions (`major` / `minor` / `patch` / `pre` / `get`) plus the `compare` / `vcs` / `completion` subcommands. The new version is always written to stdout, so it fits naturally into shell pipelines.

## Why

Existing version-bump CLIs tend to be either too generic (a regex is required on every invocation) or limited to one specific file format. `bump-semver` takes the opposite stance: it handles exactly the formats its author actually uses, and adds new ones only when a concrete need appears. The result is a tool that is small, opinionated, and predictable.

## Install

```bash
brew install kawaz/tap/bump-semver
```

`kawaz/tap` is [`kawaz/homebrew-tap`](https://github.com/kawaz/homebrew-tap). The two-step form that adds the tap first also works: `brew tap kawaz/tap && brew install bump-semver`.

Pre-built binaries for Linux / macOS / Windows (amd64, arm64) are also published on GitHub Releases.

### Verifying where a binary was built

Binaries from v0.49.0 onwards carry an [artifact attestation](https://docs.github.com/en/actions/concepts/security/artifact-attestations) that records which commit this repository's release workflow built them from. You can verify it with the [GitHub CLI](https://cli.github.com/):

```bash
# A downloaded binary
gh attestation verify bump-semver-linux-amd64 --repo kawaz/bump-semver \
  --signer-workflow kawaz/bump-semver/.github/workflows/release.yml

# A binary installed with Homebrew
gh attestation verify "$(command -v bump-semver)" --repo kawaz/bump-semver \
  --signer-workflow kawaz/bump-semver/.github/workflows/release.yml
```

The command exits 0 when verification succeeds, and non-zero for a modified file or a file without an attestation. The attestation proves only where the binary was built, not that the code is safe.

## Usage

```
bump-semver get <INPUT...>
bump-semver <major|minor|patch|pre> <INPUT...> [--write]
bump-semver compare <eq|lt|le|gt|ge|...> <BASE> <OTHER...>
bump-semver vcs get <root|backend|current-branch|worktree-name|default-branch|default-branch-path>
bump-semver vcs get commit-id [--rev REV]
bump-semver vcs get latest-tag [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get latest-release [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get <repository|repository-url> [--remote NAME]
bump-semver vcs is <clean|dirty|git|jj|worktree|on-default-branch>
bump-semver vcs diff [-s|--name-status] [-q|--quiet] REV [PATH..] [--excludes PATTERN]...
bump-semver vcs commit -m MSG <PATH..|--staged>
bump-semver vcs commit --amend [-m MSG] [PATH..|--staged]
bump-semver vcs fetch [REMOTE]
bump-semver vcs push --branch NAME [--remote REMOTE] [--jj-bookmark-auto-advance]
bump-semver vcs bookmark set NAME [-r REV] [--allow-backwards]
bump-semver vcs promote
bump-semver vcs sync --onto REF
bump-semver vcs tag push --rev REV NAME [--remote REMOTE] [--allow-move]
bump-semver vcs tag delete NAME [--remote REMOTE]
bump-semver vcs outdated FROM TO[..]
bump-semver completion <bash|zsh|fish|powershell>
bump-semver --version [--json]
bump-semver --help | --help-full
```

`<INPUT>` is a **FILE path**, a **raw VER string**, **`-` (read one VER line from stdin)**, **`vcs:REV[:FILE]` or `vcs:<func>(...)`** (read from the VCS, see [vcs: input](#vcs-input)), or **`cmd:<shell-command>`** (read from a shell command's output, see [cmd: input](#cmd-input)). When several are given, kinds may be mixed.

Every command above also accepts a global `-C PATH` / `--cwd PATH` (like `git -C`). It may appear anywhere in argv and changes to `PATH` before anything else runs, so it works as a shorthand for `(cd PATH && bump-semver ...)`.

Help comes in three tiers:

- `bump-semver --help` / `-h`: a short overview that fits on one screen (the action list and the main ways to use the tool)
- `bump-semver --help-full`: the complete reference (supported file formats table, all Examples, exit codes, and so on)
- `bump-semver <command> --help`: per-command detail. `bump-semver patch --help` shows the bump help shared by major / minor / patch, `bump-semver pre --help` the three pre modes, and `bump-semver compare --help` all 20 operators including the precision suffixes. Each `vcs` subcommand has one too, e.g. `bump-semver vcs get --help`

### Actions

| Action | Effect |
|---|---|
| `major` | Bump major (`X.0.0`); pre-release / build metadata are dropped by default |
| `minor` | Bump minor (`x.Y.0`); same as above |
| `patch` | Bump patch (`x.y.Z`); same as above |
| `pre`   | Advance / overwrite / remove the pre-release counter (three modes, see below) |
| `get`   | Print the current version (also serves as a consistency check across multiple INPUTs) |

### compare subcommand

```
bump-semver compare <OP> <BASE> <OTHER...>
```

`<OP>` is one of `eq` / `lt` / `le` / `gt` / `ge`. Comparison follows SemVer 2.0.0 ordering (build metadata is excluded from ordering, and differences in prefix and separator are normalized). `<BASE>` is the reference; each `<OTHER>` is evaluated independently as "BASE OP OTHER" ([DR-0023](./docs/decisions/DR-0023-n-arg-extension.md)).

| OP | True when |
|---|---|
| `eq` | BASE equals every OTHER |
| `lt` | BASE is less than every OTHER |
| `le` | BASE is less than or equal to every OTHER |
| `gt` | BASE is greater than every OTHER |
| `ge` | BASE is greater than or equal to every OTHER |

Exit codes: `0` = true / `1` = false / `2` = error (the same convention as `test` and `dpkg --compare-versions`). On `1`, after every OTHER has been evaluated, each failing pair is described on stderr, one line each (in the form `compare gt: VERSION (0.26.3) is not greater than O1=vcs:main@origin (0.27.0)`). `-qq` suppresses it.

Each OP may carry a `-major` / `-minor` / `-patch` suffix that truncates the comparison to that precision ([DR-0017](./docs/decisions/DR-0017-compare-precision-suffix.md)). 5 kinds × 4 precisions = 20 operators.

When an OTHER is a `vcs:REV` without a FILE, BASE's path is used: `compare gt VERSION vcs:main vcs:v1.0.0` reads `vcs:main:VERSION` and `vcs:v1.0.0:VERSION`.

```bash
bump-semver compare eq Cargo.toml v1.2.3 && echo same
bump-semver compare lt 1.2.3-rc.1 1.2.3                       # exit 0 (rc < release)
bump-semver compare eq-major 1.2.3 1.9.7                      # exit 0 (same major)
bump-semver compare eq-patch 1.2.3 1.2.3-rc.1                 # exit 0 (pre-release ignored)
bump-semver compare lt-minor Cargo.toml vcs:origin/main       # only a minor-or-below difference?
bump-semver compare gt VERSION 'vcs:main@origin' 'vcs:v1.0.0' # ahead of both main and v1.0.0?
```

### vcs subcommands

```
bump-semver vcs get <key>                              # see the table below for keys
bump-semver vcs is <clean|dirty|git|jj|worktree|on-default-branch>
bump-semver vcs diff [-s|--name-status] [-q|--quiet] REV [PATH..] [--excludes PATTERN]...
bump-semver vcs commit -m MSG PATH..
bump-semver vcs commit -m MSG --staged
bump-semver vcs commit --amend [-m MSG] [PATH.. | --staged]
bump-semver vcs fetch [REMOTE]
bump-semver vcs push --branch NAME [--remote REMOTE]   # jj users may also write --bookmark
bump-semver vcs bookmark set NAME [-r REV] [--allow-backwards]
bump-semver vcs promote                                # move the default branch up to the current commit
bump-semver vcs sync --onto REF                        # rebase the current branch / workspace onto REF
bump-semver vcs tag push --rev REV NAME [--remote REMOTE] [--allow-move]
bump-semver vcs tag delete NAME [--remote REMOTE]      # idempotent (like rm -f)
bump-semver vcs get latest-tag [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get latest-release [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get <repository|repository-url> [--remote NAME]   # default remote: origin
bump-semver vcs outdated FROM TO[..]                   # freshness check for derived files (one pair)
bump-semver vcs outdated -- FROM TO[..] -- FROM TO[..] [-- ...]   # multiple pairs
bump-semver vcs outdated [--explain] FROM TO[..]       # diagnostic output (always exits 0)
bump-semver vcs outdated [--strict] FROM TO[..]        # exit 1 when a literal FROM matches nothing
```

A small family of helpers that hide the differences between git and jj ([DR-0020](./docs/decisions/DR-0020-vcs-subcommands.md)). They exist so that justfiles, Taskfiles, and similar scripts do not have to branch on git vs jj by hand every time. `bump-semver` already reads from the VCS through `vcs:` inputs, so these helpers live in the same binary as an extension of that.

- `vcs get`: print one value from the VCS (read-only)
- `vcs is`: a predicate; the exit code is the answer
- `vcs diff`: print a patch. `-s` / `--name-status` lists M/A/D per file; `-q` / `--quiet` reports whether there is a diff through the exit code (like `git diff --quiet`)
- `vcs commit`: a commit that requires paths by default, for safety. It also has `--staged` / `--amend`
- `vcs fetch` / `vcs push`: talking to the remote. There is no `--force`, and non-fast-forward is reported as exit 5
- `vcs bookmark set` / `vcs promote` / `vcs sync`: create or move a branch (a bookmark in jj), and bring work into the default branch
- `vcs tag push` / `vcs tag delete`: create and push a tag in one operation / delete it idempotently. Moving an existing tag must be requested explicitly with `--allow-move`, and an existing tag at a different rev is reported as exit 4
- `vcs get latest-tag` / `vcs get latest-release`: get the latest version from the tag list / GitHub Releases. The `vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])` inputs return the same value in one line
- `vcs outdated`: check whether derived files (translations, generated files, ...) have fallen behind their source

**`vcs get <key>`** — print a value on stdout:

| Key | Output |
|---|---|
| `root` | Absolute path of the repository root |
| `backend` | `git` or `jj` (jj on a colocated repository) |
| `current-branch` | The unambiguous current branch (git) / bookmark (jj). DETACHED HEAD, no bookmark at the head, or multiple bookmarks at the same head → exit 4 |
| `commit-id` | The 40-character git commit SHA of `--rev REV`. Without `--rev`, the latest fixed commit (`HEAD` on git; on jj, the nearest ancestor of `@` that is not the working copy). Accepts any backend-native rev (bookmark, tag, change id, SHA, `HEAD~3`, ...); `origin/main` and `main@origin` are translated into each other |
| `worktree-name` | Name of the linked worktree (git) / secondary workspace (jj). An empty line on the main worktree / default workspace |
| `default-branch` | Name of the default branch (`main` / `master` / `trunk`, ...). Resolved from `refs/remotes/origin/HEAD` when set, otherwise by probing locally |
| `default-branch-path` | Absolute path of the worktree (git) / workspace (jj) that has the default branch checked out. None → exit 4. Several, with no workspace named after the default branch to break the tie → exit 5 |

`latest-tag` / `latest-release` / `repository` / `repository-url` are described further below.

**`vcs is <pred>`** — the exit code is the answer (0 = true, 1 = false, nothing on stderr):

| Predicate | Meaning |
|---|---|
| `clean` | Nothing needs committing. **git**: `git diff --quiet` and `git diff --cached --quiet` (untracked files are ignored). **jj**: `@` is empty (the `empty` template). jj snapshots on read, so new files also count as dirty. This difference from git is intentional |
| `dirty` | The negation of `clean` |
| `git` / `jj` | The detected (or `--vcs`-forced) backend matches |
| `worktree` | The cwd is a linked worktree (git) / secondary workspace (jj). False on the main worktree / default workspace |
| `on-default-branch` | The current branch / bookmark equals the default branch. False when the current branch cannot be determined (DETACHED HEAD, no bookmark) |

**`vcs diff REV [PATH..]`** — print the patch between `REV` and the working copy on stdout. git runs `git diff REV [-- PATH..]`; jj runs `jj diff --from REV --to @ [-- PATH..]`. Both compare REV against the working copy, including uncommitted changes.

`-s` / `--name-status` switches the output to one `<CODE>\t<path>` line per file (M/A/D = modified / added / deleted). git's output is used as is; jj's `--summary` output (space-separated) is converted to tab-separated form, so the result is the same on both backends.

On `vcs diff`, `-q` / `--quiet` does more than the global "print nothing on stdout": like `git diff --quiet`, it also reports whether there is a diff through the exit code: **exit 0 = no diff, exit 1 = diff present**. stdout is empty, and stderr is still printed unless `-qq` is used. With `-s -q`, `-q` wins (stdout is empty, the exit code reflects the diff). Use it to check "has anything changed since REV?" in scripts. On the other vcs subcommands, `-q` only suppresses stdout and says nothing about diffs.

Path handling: nonexistent `PATH` arguments are silently ignored. When every given `PATH` is ignored, stdout is empty and the exit code is 0; the command does not widen to a diff of every file the way `git diff REV --` would (under `-q` this is also exit 0 = no diff). A file that exists in `REV` but has been deleted in the working copy is not shown when named explicitly as a `PATH` (a full diff with no `PATH` does show the deletion). Besides literal paths, `PATH` accepts `glob:<pattern>` and `file:<path>` (see below).

`--excludes PATTERN` removes paths from the diff (repeatable; accepts literal / `glob:` / `file:`). When `--excludes` is used, at least one `PATH` is required (excluding from "everything" with no `PATH` is not accepted and exits 2). Put flags before `--`: everything after `--` is treated as a `PATH`, including tokens that look like flags, and a `PATH` that starts with `-` triggers a warning on stderr.

Exit codes (the full list is further below): `0` success / predicate true (including no diff under `vcs diff -q`); `1` predicate false (`vcs is`, a diff under `vcs diff -q`, stale under `vcs outdated`, ...); `2` usage error; `3` VCS subprocess error (including "not a repository" and an unresolvable REV); `4` ambiguous answer or integrity violation; `5` non-fast-forward (`vcs push` / `vcs promote` / `vcs bookmark set`), and `vcs get default-branch-path` when the candidate cannot be narrowed down.

```bash
bump-semver vcs get backend                  # git
bump-semver vcs get root                     # /path/to/repo
bump-semver vcs get current-branch           # main
bump-semver vcs get default-branch           # main
ROOT=$(bump-semver vcs get root) || exit

bump-semver vcs is clean && bump-semver patch VERSION --write
if bump-semver vcs is git; then ... fi
bump-semver vcs is dirty || echo "nothing to commit"
bump-semver vcs is on-default-branch && bump-semver vcs push --branch main

bump-semver vcs diff HEAD~1                   # full diff since the previous commit
bump-semver vcs diff main@origin VERSION      # what changed in VERSION vs the remote main
bump-semver vcs diff HEAD~1 src lib           # diff limited to directories
bump-semver vcs diff -s HEAD~1                # M/A/D file list (git --name-status format)
# exit 0 means no diff in VERSION
bump-semver vcs diff -q HEAD~1 -- VERSION && echo "VERSION unchanged"
bump-semver vcs diff -q HEAD~1 src/ --excludes 'glob:src/**/*_test.go'
```

**`vcs commit`** — three commit modes, leaning toward safety:

| Mode | Behavior |
|---|---|
| `-m MSG PATH..` | Stage and commit the listed paths. Deleted tracked files are committed as deletions. A path that exists nowhere is a VCS error (exit 3). If nothing changed, no commit is made and the exit code is 0 (idempotent). With `--allow-nonexistent-path`, missing paths are silently dropped (this also drops tracked files that were deleted, so leave it off when you want a deletion committed) |
| `-m MSG --staged` | Commit all staged / dirty changes at once. **git**: commits the index. **jj**: commits the whole `@` (jj stages automatically). Nothing to commit → exit 0 (idempotent) |
| `--amend [-m MSG] [PATH.. \| --staged]` | Fold the changes into the previous commit instead of creating a new one. Accepts `PATH..` / `--staged` like the two modes above (details below the table) |

`--amend` in detail:

- Bare `--amend` folds the same scope as `--staged`. **git**: folds the staged index into `HEAD` (unstaged changes are not included). **jj**: folds the whole `@` snapshot into `@-` (jj stages automatically, so every change is included)
- `--amend --staged` is the same as bare `--amend`
- `--amend PATH..` folds only the listed paths. As in path mode, nothing happens if nothing changed
- Bare `--amend` can run even with no changes, as a message-only amend
- With `-m` the previous message is rewritten; without it the message is kept
- Equivalent commands: git → `git add -A -- PATHS; git commit --amend [-m\|--no-edit] -- PATHS`; jj → `jj squash --from @ --into @- [-m MSG \| -u] [-- PATHS]`

**`-a` / `--all` is intentionally not provided**. jj stages every working-copy change automatically, so an `-a` that sweeps up unstaged changes is an easy way to commit things by accident. Use `--staged` (commit every change) or name the `PATH..` explicitly. Passing `-a` exits 2 with a message pointing at `--staged` / `PATH..`.

To list several candidate version files and commit only those that exist, use `--allow-nonexistent-path`:

```bash
# Commit whichever version files exist and skip the rest (works regardless of the project)
bump-semver vcs commit --allow-nonexistent-path -m "bump version" VERSION Cargo.toml package.json pyproject.toml
```

Exit codes for `vcs commit`: `0` success, or nothing to do; `2` usage error (missing `-m`, `-a` rejected, `--staged` combined with `PATH`, no mode given); `3` VCS subprocess error (not a repository, a nonexistent path, the commit failed).

```bash
bump-semver vcs commit -m "bump 1.2.3" VERSION         # commit only VERSION (errors if missing)
bump-semver vcs commit --staged -m "release: 1.2.3"     # commit everything staged
bump-semver vcs commit --amend                          # fold into the previous commit (git: index, jj: @), keep the message
bump-semver vcs commit --amend -m "release: 1.2.3 (final)"  # rewrite the previous commit's message
bump-semver vcs commit --amend VERSION                  # fold only VERSION into the previous commit
bump-semver vcs commit --amend --staged -m "fixup"      # fold everything staged into the previous commit
```

**`vcs fetch [REMOTE]`** — fetch refs from the given remote (default `origin`).

- **git**: `git fetch <remote>`
- **jj**: `jj git fetch --remote <remote>`

Pass `REMOTE` either as a positional or via `--remote NAME`. Supplying both is a usage error, so there is no question of which one wins. Refspec selection, pruning, and tag control are intentionally not wrapped (use plain `git fetch ...` / `jj git fetch ...` directly when you need them; flags such as `--prune` are rejected as unknown flags with exit 2).

**`vcs push --branch NAME [--remote REMOTE] [--jj-bookmark-auto-advance]`** — push `NAME` to `REMOTE` (default `origin`). `--branch` is the canonical flag; jj users may also write `--bookmark`, jj's own term. Both set the same value, so passing both is a usage error.

| Aspect | Behavior |
|---|---|
| Execution | **git**: `git push <remote> <name>:<name>` (an explicit refspec, so the `push.default` setting has no effect). **jj**: `jj git push --bookmark <name> --remote <remote>` followed by `jj git export`, which keeps the refs of a colocated `.git` in sync |
| `jj git export` failure | Retried once (transient packed-refs locks and HEAD races usually clear). If the retry also fails, exit 3 with recovery guidance that names the matching [jj-vcs/jj issue](https://github.com/jj-vcs/jj/issues) (`#493` ref-hierarchy clash, `#6098` HEAD race, `#6203` packed-refs) |
| NAME required | Nothing is inferred from the current branch / bookmark. This prevents the "which ref did I just push?" accident |
| Idempotent | If the remote is already up to date, exit 0. git / jj's own `Everything up-to-date` / `Nothing changed` line is passed through to stderr, so you can see that nothing happened |
| Non-fast-forward | The remote rejected the push → **exit 5**. git / jj's stderr is passed through as is, with nothing added. Recovery is up to the user (`fetch` and integrate; if you really mean to rewrite the remote history, run plain `git push --force-with-lease` directly) |
| `--force` / `--tags` | Not provided (passing `--force` exits 2). A force push rewrites the remote history, which is outside what a SemVer helper should do. Use `vcs tag push` to push tags |
| `--jj-bookmark-auto-advance` | **A jj-only opt-in**. Before pushing, move the bookmark forward to the commit that should be published (details below the table). Does nothing on a git repository |

`--jj-bookmark-auto-advance` in detail (requires jj 0.39 or later):

- The target is `@-` when `@` is clean (an empty working copy) and `@` when it is dirty (non-empty, usually already described). On a clean `@` where the bookmark already sits at `@`, the bookmark is left where it is and pushed as is
- If the target commit has no description, the command stops with exit 3 (jj would refuse to push that commit). Run `jj describe` and try again
- The move itself is delegated to `jj bookmark advance` and only goes forward. If the bookmark is not in `ancestors(@)` (the move would be sideways or backwards), the command stops with exit 3 and the bookmark is not moved
- If the bookmark does not exist, nothing is moved and the normal push runs
- In jj, the convention is to keep bookmarks on confirmed commits (`@-`) and treat `@` as the working copy in progress. This flag saves you from typing `jj bookmark move` by hand on every bump

```bash
bump-semver vcs fetch                      # fetch origin
bump-semver vcs fetch upstream             # fetch a specific remote

bump-semver vcs push --branch main         # push main to origin
bump-semver vcs push --branch main --remote upstream

# A common pre-release check (Taskfile example):
bump-semver vcs is clean \
  && bump-semver vcs fetch \
  && bump-semver vcs push --branch main

# jj: advance the bookmark automatically, then push (no manual `jj bookmark move`)
bump-semver vcs push --branch main --jj-bookmark-auto-advance
```

Exit codes for `vcs push`: `0` success / nothing to do; `2` usage error (`--branch` / `--bookmark` missing or both given, `--force` passed, positional arguments, unknown flag, a branch name that starts with `-`, contains whitespace, or starts with `refs/`); `3` VCS subprocess error (unknown remote, network, a `jj git export` failure that persisted after the retry, `--jj-bookmark-auto-advance` refused to move); `5` non-fast-forward (see git / jj's stderr for how to recover).

**`vcs bookmark set NAME [-r/--rev REV] [--allow-backwards]`** — create or move a branch (git) / bookmark (jj). Without `REV`, git uses `HEAD` and jj uses `@`.

- If `NAME` does not exist, it is created at `REV`. If it is already at `REV`, nothing happens (idempotent)
- If `NAME` is an ancestor of `REV`, it is moved forward (fast-forward). Anything else (a backwards or sideways move) exits 5; only with `--allow-backwards` is it moved unconditionally
- **git**: checks with `git merge-base --is-ancestor`, then runs `git update-ref refs/heads/<NAME> <SHA>`. It works even when another worktree has `NAME` checked out (that worktree shows "branch is ahead" until it is pulled / reset)
- **jj**: runs `jj bookmark set <NAME> -r <REV>` (`--allow-backwards` is passed on as the flag of the same name)
- `origin/main` and `main@origin` are translated to match the backend

Exit codes: `0` success (including when `NAME` is already at `REV`); `2` usage error (`NAME` missing or malformed, empty `--rev` value); `3` VCS subprocess error (unresolvable REV, a race while writing the ref, not a repository); `5` non-fast-forward.

**`vcs promote`** — move the default branch (bookmark in jj) forward to the commit you are working on. It does not push; run `vcs push --branch <default>` afterwards to share it.

- It only moves forward. If the default branch has commits that the current commit does not contain, it exits 5. Bring them in first with `vcs sync --onto <default>`
- **git**: checks ancestry, then runs `git update-ref refs/heads/<default> <SHA of the current commit>`. It works even when the main worktree has the default branch checked out (the main worktree shows "branch is ahead" until it is pulled / reset)
- **jj**: runs `jj bookmark set <default> -r @-`

Exit codes: `0` success (including when the default branch is already at the current commit); `2` usage error (positional arguments); `3` VCS subprocess error, or not a repository; `5` non-fast-forward.

**`vcs sync --onto REF`** — rebase the current branch / workspace onto `REF`. To keep the side effect predictable, `--onto` is required and the default branch is never picked automatically.

- **git**: `git rebase <REF>` on the current branch
- **jj**: `jj rebase -d <REF>` for the whole workspace
- Conflicts are returned as exit 3; resolve them with git / jj's usual workflow

Exit codes: `0` success; `2` usage error (empty `--onto` value, positional arguments); `3` VCS subprocess error (conflict, unknown ref, not a repository).

```bash
bump-semver vcs bookmark set my-feature                # create / move to the current commit (git: HEAD, jj: @)
bump-semver vcs bookmark set my-feature -r HEAD~1 --allow-backwards

# Bring the work in a linked worktree into the default branch and push it
bump-semver vcs sync --onto origin/main \
  && bump-semver vcs promote \
  && bump-semver vcs push --branch main
```

**`vcs tag push --rev REV NAME [--remote REMOTE] [--allow-move]`** — create (or move) the tag `NAME` at `REV` and push it to `REMOTE` (default `origin`) as a single operation. When it returns successfully, the tag on the remote is guaranteed to point at `REV`. The local tag is the means, not the goal, so no local tag is left behind without being pushed.

| Aspect | Behavior |
|---|---|
| Execution | **git**: `git tag NAME REV` (`git tag -f` with `--allow-move`) followed by `git push origin refs/tags/NAME` (`--force` only with `--allow-move`). **jj**: `jj tag set NAME -r REV` (with `--allow-move` when moving) → `jj git export` → push with git, because jj (as of 0.41) has no way to push an individual tag |
| Re-push at the same rev | If the local tag already points at `REV`, the local create is skipped and only the push runs. This recovers from a previous run where the local create succeeded but the push failed. If the remote matches too, nothing happens |
| Different rev (no flag) | **Exit 4** with no side effects (no local move, no push). It is kept separate from the generic VCS error (`3`) so callers can tell an integrity violation apart |
| Different rev (`--allow-move`) | Move the local tag and force-push it. A tag ref has no remote-tracking ref, so `--force-with-lease` would be no safer; plain `--force` is used. The explicit `--allow-move` and the prior different-rev check are what guard the overwrite |
| Bad REV | **Exit 3** as soon as resolution fails (before any side effect). Distinguishable both from a drifted tag (4) and from a git / jj failure (3, with git / jj's stderr) |
| `--force` / `--tags` / `--all` | Not provided. `--force` cannot tell a same-rev re-push from a rewrite to a different rev, so moving is requested explicitly with `--allow-move`. Bulk operations are not handled |

**`vcs tag delete NAME [--remote REMOTE]`** — delete the tag both locally and on the remote. Like `rm -f`, it is idempotent: exit 0 even if the tag is missing on one side or both.

- **git**: checks for the local tag with `git rev-parse -q --verify refs/tags/NAME` before deleting it (plain `git tag -d NAME` fails when the tag is missing), then runs `git push origin :refs/tags/NAME` (git returns exit 0 even when the remote tag does not exist)
- **jj**: `jj tag delete NAME` (exit 0 even if the tag is missing) → `jj git export` → the same `git push origin :refs/tags/NAME`
- A real failure on the remote side (unknown remote, network down) is exit 3. In that case the local tag may already be gone. The typical use, "the remote is fine, I just want to clean up an old local tag", takes priority, so the command does not wait for the remote to succeed before deleting locally
- There is no `--allow-missing` (delete is already idempotent, so it is not needed)

```bash
# Tag HEAD as v1.2.3 and push it to origin
bump-semver vcs tag push --rev HEAD v1.2.3
# Move v1.2.3 back by one commit (force-push)
bump-semver vcs tag push --rev HEAD~1 v1.2.3 --allow-move
# Tag main and push it to a remote other than origin
bump-semver vcs tag push --rev main v1.2.3 --remote upstream
# Delete from local and origin (idempotent)
bump-semver vcs tag delete v0.9.0
```

Exit codes for `vcs tag push`: `0` success (including a re-push at the same rev); `2` usage error (`NAME` / `--rev` missing, malformed `NAME`, `--force` passed, extra positional); `3` VCS subprocess error (bad REV, unknown remote, network); `4` integrity violation (an existing tag points at a different rev and `--allow-move` was not given). For `vcs tag delete`: `0` success, or already absent; `2` usage error; `3` VCS subprocess error.

**`vcs get latest-tag [--include-prerelease] [--repository REPO] [--json]`** and **`vcs get latest-release [--include-prerelease] [--repository REPO] [--json]`** ([DR-0032](./docs/decisions/DR-0032-vcs-get-latest-by-source-verb.md)) — print the largest tag / GitHub Release by SemVer order. Whether to search the tag list or GitHub Releases is chosen by the key name. The same value is also available through the `vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])` inputs (a simple form without options, see [vcs: input](#vcs-input)).

| Flag | Default | Meaning |
|---|---|---|
| `--repository REPO` | the cwd repository | An external repository to query: `owner/repo` (GitHub shorthand, expanded to `https://github.com/...`) or an HTTPS / SSH URL. `latest-tag` uses `git ls-remote --tags` (no gh needed); `latest-release` uses `gh release list -R` (gh required) |
| `--include-prerelease` | excluded | Also consider pre-release tags (`v1.2.3-rc.1`, etc.) |
| `--json` | SemVer only | The same 12-field JSON as `get --json` (`{"name":..., "version":..., "semver":..., "major":..., ...}`). `.version` is the tag string as is, `.semver` is the SemVer with the prefix removed, and `.name` is the prefix taken from a monorepo-style tag such as `pkf-tasks@0.0.13` |

```bash
bump-semver vcs get latest-tag                       # cwd: 1.2.3 (SemVer only)
bump-semver vcs get latest-tag --json | jq -r .version  # the tag string as is (e.g. v1.2.3)
bump-semver vcs get latest-tag --include-prerelease  # also consider v1.2.3-rc.1
# An external repository (git ls-remote --tags)
bump-semver vcs get latest-tag --repository kawaz/pkf-tasks
bump-semver vcs get latest-release                   # cwd repository: largest GitHub Release (needs gh)
# An external repository's GitHub Release, as JSON
bump-semver vcs get latest-release --repository kawaz/bump-semver --json

# The one-line form, used as an input:
bump-semver compare gt VERSION 'vcs:latest-tag()'    # above the latest tag?
bump-semver get 'vcs:latest-release(kawaz/pkf-tasks)' # latest Release of an external repository
```

Exit codes: `0` success; `2` usage error (extra positional arguments); `3` VCS / gh subprocess error, `gh` missing for `latest-release`, or no tag / Release readable as SemVer.

`--vcs jj|git|auto` works here too. To look at the git side of a colocated repository, force it with `bump-semver vcs get backend --vcs git` (or `vcs is git --vcs git`).

**`vcs get repository [--remote NAME]`** and **`vcs get repository-url [--remote NAME]`** ([DR-0041](./docs/decisions/DR-0041-vcs-get-repository.md)) — an identifier for the repository, derived from a remote. You no longer have to write something like `basename $(git remote get-url origin) .git` yourself (plus the branches for jj / linked worktrees / named workspaces). `repository` is the `owner/repo` form (GitHub's standard form; GitLab subgroups keep every level: `group/sub/repo`), and `repository-url` is the same remote normalized to `https://host/owner/repo`, handy for opening in a browser or embedding in release notes. The output of `vcs get repository` is exactly what `vcs get latest-tag --repository <R>` accepts, so the two combine without reformatting.

| Aspect | Behavior |
|---|---|
| Remote selection | `--remote NAME` picks one explicitly. Without it: `origin` is used if it exists; without `origin`, the only remote is used if there is exactly one; without `origin` and with 0 or 2+ remotes, the answer is ambiguous (exit 4) |
| URL normalization | Accepts scp-style (`git@host:path`), `ssh://`, `git://`, and `http(s)://`. User info is removed, the scheme becomes `https`, the host's port is kept (self-hosted forges on non-standard ports keep working), and a trailing `.git` / `/` is removed |
| Local remotes | A remote that points at a local filesystem path (`/path/to/repo`, `file://...`) has no forge host to derive owner/repo from, so it exits 3 with a message suggesting `git remote get-url <name>` for the raw value |

```bash
bump-semver vcs get repository                        # kawaz/bump-semver
bump-semver vcs get repository-url                    # https://github.com/kawaz/bump-semver
bump-semver vcs get repository --remote upstream      # owner/repo of a remote other than origin
# Combine with latest-tag's external-repository option
bump-semver vcs get latest-tag --repository "$(bump-semver vcs get repository --remote upstream)"
```

Exit codes: `0` success; `2` usage error (`--remote` combined with another key, empty `--remote` value); `3` VCS subprocess error, an explicit `--remote` that cannot be resolved, or a remote URL pointing at the local filesystem; `4` no single remote can be chosen (no `origin`, and 0 or 2+ candidates).

**`vcs outdated FROM TO[..]`** (spec: [glob-backref v0.1.0](./docs/specs/glob-backref-v0.1.0.md)) — a predicate: compares committer timestamps to check that each derived file `TO` is at least as new as its source `FROM`. If one is older (stale), exit 1. It uses an extension of the `glob:` pattern: variable parts of FROM (`*` / `**` / `{a,b,c}` / `[abc]`) are captured in order of appearance and can be referenced in TO as `$N` / `${N}`. `?` is not available and is a pattern syntax error (exit 2). `--explain` prints every expanded `(source → derived)` row with its freshness (a diagnostic mode that exits 0 even when stale). With `--strict`, a literal FROM that matches nothing exits 1 (without it, only a warning is printed and the exit code is 0).

| Aspect | Behavior |
|---|---|
| FROM shape | A literal path (`README.md`) or `glob:<pattern>` (several sources). Captures are per source |
| TO shape | Several per pair. A literal path that may contain `$N` / `{}`, or a pattern starting with `glob:`. FROM itself is automatically removed from its own set of derived files |
| TO expansion | `{a,b,c}` is always fully expanded; if any of them is missing, it is reported as missing. In a TO that starts with `glob:`, `*` / `**` / `[]` search the filesystem, and no match is simply ignored. A TO that does not start with `glob:` is treated as a literal path after the captures are filled in |
| Pair separator | `--` between pairs. With one pair, `--` may be omitted. With two or more pairs, each pair needs a leading `--` |
| Backref numbering | Each `*` / `**` / `{}` / `[]` takes one `$N` number in order of appearance. `$0` / `${0}` is the whole matched path. For 10 and above write `${N}` (`$10` is ambiguous and is an error). An out-of-range N is the empty string |
| Freshness | `derived_ts < source_ts` means stale. A derived file that was never committed is untracked (exit 1, like stale) |
| `**` matching zero levels | `**` can match zero directory levels, and then `$N` is `.`. `${1}/foo` is treated as `foo` and never becomes `/foo` (an absolute path) |
| `glob:` TO and captures | In a TO that starts with `glob:`, glob metacharacters inside captured values are wrapped in a character class (`a*b` → `a[*]b`) so they stay literal. The template's own `*` / `**` / `{}` / `[]` still act as glob |
| `--explain` | Prints `source → derived [status]` rows. The status is `fresh: derived ts >= source ts` / `stale: derived N commit(s) behind source` / `missing, will fail` / `untracked: derived has no commit ts` |
| `--strict` | A literal FROM with no match → exit 1 (for catching typos in a pre-release check). Without it, a warning is printed and the exit code is 0 |
| Shell escaping | `$N` / `{}` are special to the shell, so **always single-quote** FROM / TO (bump-semver does not interpret escapes itself) |

```bash
# TypeScript src/ → compiled lib/ ($1 = the ** part, $2 = the * part)
bump-semver vcs outdated 'glob:src/**/*.ts' 'lib/$1/$2.js'

# Translations (one source, several required derived files)
bump-semver vcs outdated README.md 'README-{ja,en}.md'

# Code generation (proto/ → generated/, keeping deep paths)
bump-semver vcs outdated 'glob:proto/**/*.proto' 'generated/$1/$2.pb.go'

# All three pairs in one command
bump-semver vcs outdated \
  -- 'glob:src/**/*.ts'       'lib/$1/$2.js' \
  -- README.md                 'README-{ja,en}.md' \
  -- 'glob:proto/**/*.proto'   'generated/$1/$2.pb.go'

# Diagnose: the full expansion and the freshness of each derived file
bump-semver vcs outdated --explain 'glob:src/**/*.ts' 'lib/$1/$2.js'
# →
# src/foo.ts      →  lib/foo.js      [fresh: derived ts >= source ts]
# src/sub/bar.ts  →  lib/sub/bar.js  [missing, will fail]

# Pre-release check: catch a typo in a literal FROM (e.g. `README-ja.MD`) with exit 1
bump-semver vcs outdated --strict README.md 'README-{ja,en}.md'
```

Exit codes for `vcs outdated`: `0` every derived file is fresh (with `--explain`, 0 regardless of status; `vcs outdated` with no arguments prints help and exits 0); `1` at least one derived file is stale / missing / untracked, or a literal FROM matched nothing under `--strict`; `2` usage error (malformed pair, `$10` (ambiguous), malformed backref, unsupported pattern syntax `?` / nested `{}` / `[^...]`); `3` VCS subprocess error (outside a repository, etc.). File names that literally contain `*` / `{` / `}` / `,` / `[` / `]` / `?` / `~` are out of scope and may not be handled correctly.

### Flags

| Flag | Description |
|---|---|
| `-C`, `--cwd PATH`     | Change to `PATH` before running (global; may appear anywhere, before or after the subcommand or action) |
| `--pre PRE`            | Set the pre-release identifiers (e.g. `--pre rc.0`) |
| `--no-pre`             | Remove the pre-release |
| `--build-metadata META`| Set the build metadata (e.g. `--build-metadata sha.abc`) |
| `--no-build-metadata`  | Remove the build metadata |
| `--write`              | Write the bumped version back to each FILE input (`major` / `minor` / `patch` / `pre` only) |
| `--vcs jj\|git\|auto`  | Force the backend for `vcs:` inputs and `vcs` subcommands (default `auto`) |
| `--define-rule PATTERN` | Start a custom extraction rule for input files matching `PATTERN` (absolute / relative path, basename, or `glob:<pattern>`). See [Custom rules](#custom-rules---define-rule) |
| `--format FMT`         | Rule body: the input file's format `text\|json\|yaml\|toml\|xml` |
| `--version-path DOTPATH` | Rule body: where the version lives in `json\|yaml\|toml\|xml` (e.g. `$.version`) |
| `--version-regex REGEX` | Rule body: a regex that extracts the version (the first capture group is used; it must match exactly once in the file) |
| `--name-path DOTPATH`  | Rule body: where the package name lives (optional) |
| `--name-regex REGEX`   | Rule body: a regex that extracts the package name (optional) |
| `--glob-dotfile`       | `glob:` includes dotfiles (`=true` / `=false` required) |
| `--glob-gitignored`    | `glob:` respects `.gitignore` (`=true` / `=false` required; default true) |
| `--glob-ignorecase`    | `glob:` matches case-insensitively (bare = true) |
| `--no-hint`            | Print no `hint:` lines |
| `-q`, `--quiet`        | Print neither stdout nor `hint:` lines. `get` still prints its value. On `vcs diff`, reports whether there is a diff through the exit code |
| `--quiet-all`          | Print nothing on stdout, no hints, and no error output (same as `-qq`). `get` still prints its value. Use with care when debugging |
| `--json`               | Print JSON for `get` / `major` / `minor` / `patch` / `pre` / `--version` / `vcs get latest-tag` / `vcs get latest-release` (not available with `compare`) |
| `--version`, `-V`      | Print the binary's version |
| `--help`, `-h`         | Short help (one screen) |
| `--help-full`          | The complete reference (supported file formats, all Examples, exit codes, and so on) |
| `<command> --help`     | Per-command detail (`bump-semver patch --help` / `compare --help` / `vcs get --help`, ...) |

Combinations that cannot be given together: `--pre` with `--no-pre`, and `--build-metadata` with `--no-build-metadata`. `get` and `compare` reject `--write` / `--pre` / `--build-metadata` (to strip the pre-release / build metadata from `get`'s output, use `--no-pre` / `--no-build-metadata`).

`-q` / `-qq` / `--no-hint` never conflict: `-qq` includes `-q`, and `-q` includes `--no-hint`. `compare` prints nothing on stdout to begin with, so the stdout part of `-q` has no effect on it. For `get` the value itself is the deliverable, so `-q` / `-qq` still print it (so that `ref=$(bump-semver get FILE -qq 2>/dev/null)` does not capture an empty string); `-q` removes the hints and `-qq` also removes error output.

Besides its normal stdout output, `bump-semver` may print `hint:` lines on stderr depending on the situation. Every hint starts with `hint:` and all of them are suppressed together by `--no-hint` / `-q` / `-qq`. The hints:

| Hint | When it is printed | Where |
|---|---|---|
| `hint: <path> matched as <glob> fallback. Open issue if explicit support is needed.` | A FILE input was resolved by a confidence-1 fallback rule (`*.json` / `*.yaml` / `*.toml` / `*.nimble` / `*.csproj`, ...). One line per such file | Anywhere a FILE is resolved (`get` / bump actions / `compare`) |
| `hint: <path> matched as <basename> rule (suffix <suffix> stripped); use --no-hint to suppress` | The file was resolved after stripping a backup-style suffix from the end of the basename (see below) | Same as above |
| `hint: Open issue at https://github.com/kawaz/bump-semver/issues if support is needed.` | Right after the error line when a FILE fails with `unsupported file:` | Same as above |
| `hint: for a Rust workspace, put [workspace.package] version in the root Cargo.toml and let members inherit via version.workspace = true, then bump only the root file` | A `name mismatch:` occurred with a `Cargo.toml` among the inputs | `get` / bump actions |
| `hint: <N> file(s) not modified; use --write to update or --no-hint to suppress` | A bump action (`major` / `minor` / `patch` / `pre`) had a FILE input but no `--write` | Bump actions only. Never printed for VER-only bumps or for `get` / `compare` |

### Input (INPUT)

| Form | Meaning |
|---|---|
| FILE | Path to a file in a supported format (detected from the basename) |
| VER  | A semver string as is (`1.2.3` / `v1.2.3` / `1.2.3-rc.1+build.42`, ...) |
| `-`  | Read one VER line from stdin (usable once) |
| `vcs:REV[:FILE]` | Read from the content of the file at jj / git `<REV>` (backend detected automatically, see [vcs: input](#vcs-input)) |
| `cmd:<shell-command>` | Run the shell command via `bash -c` and read the first non-empty stdout line as VER (read-only, see [cmd: input](#cmd-input)) |
| `glob:<pattern>` | Expand to the paths matched by a doublestar glob ([DR-0024](./docs/decisions/DR-0024-glob-prefix.md)). Usable as a path for `get` / bump actions / `compare` / `vcs diff` / `vcs commit` / `vcs outdated`, and as the `PATTERN` of `--define-rule` |
| `file:<path>` | Read a newline-separated list of paths from `<path>`. `#` comments and blank lines are skipped, and each line is a literal path or a `glob:` pattern ([DR-0033](./docs/decisions/DR-0033-vcs-excludes-and-file-prefix.md)). Usable with `vcs diff` (`PATH` and `--excludes`) and `vcs commit` |

> **Getting the latest tag / Release**: available both as inputs and as subcommands. The `vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])` inputs are a simple one-line form that only considers stable versions (`compare gt VERSION 'vcs:latest-tag()'`). The [`vcs get latest-tag`](#vcs-subcommands) / [`vcs get latest-release`](#vcs-subcommands) subcommands have `--include-prerelease`, `--json` (the 12-field JSON), and `--repository REPO`.

To name a local file literally called `1.2.3`, write `./1.2.3` so it is not taken as a VER (Unix convention).

### Supported version syntax

```
body:  ((v|ver|version)[._-]?)?\d+[._]\d+[._]\d+   (the two body separators are the same character)
pre:   -<id>(.<id>)*                               (SemVer 2.0.0 compliant)
meta:  +<id>(.<id>)*                               (SemVer 2.0.0 compliant)
```

- The `v` / `ver` / `version` prefix is optional. The prefix may be followed by one separator `.` / `_` / `-` (e.g. `v1.2.3`, `v-1.2.3`, `version_1_2_3`). Without a prefix, the string cannot start with a separator (`.1.2.3` is an error)
- The body separator is `.` or `_`, and both positions must use the same character (`1.2_3` is an error)
- `-` is **not allowed** as a body separator (it would collide with the pre-release `-`)
- Pre-release: `rc.0`, `alpha`, `beta.1`, etc. Numeric-only identifiers must not have leading zeros
- Build metadata: `build.42`, `sha.5114f85`, etc. Leading zeros are allowed (per the SemVer spec)

The prefix and separators of the input are **kept** in the output.

### Bump behavior (dropped by default)

On bump, unless `--pre` / `--build-metadata` is given explicitly, any existing pre-release / build metadata is **dropped**.

| Input | `patch` | `pre` | `pre --pre alpha` | `pre --no-pre` |
|---|---|---|---|---|
| `1.2.3`            | `1.2.4` | error: no pre-release | `1.2.3-alpha` | `1.2.3` (no-op) |
| `1.2.3-rc.0`       | `1.2.4` (dropped) | `1.2.3-rc.1` | `1.2.3-alpha` | `1.2.3` |
| `1.2.3-rc1`        | `1.2.4` | error: not incremental | `1.2.3-alpha` | `1.2.3` |
| `1.2.3+build`      | `1.2.4` (dropped) | error: no pre-release | `1.2.3-alpha` | `1.2.3` (no-op) |
| `1.2.3-rc.0+build` | `1.2.4` (both dropped) | `1.2.3-rc.1` | `1.2.3-alpha` | `1.2.3` |

This **differs from npm's behavior (`patch 1.2.3-rc.0` → `1.2.3`, which only removes the pre-release without advancing the patch)**. A single rule applies, "`patch` always advances the patch number, and pre-release / build metadata are dropped unless given with `--pre` / `--build-metadata`", in favor of consistent behavior.

### `pre` action: three modes

- **No flag (`pre INPUT`)**: advance the counter only when the last identifier of the existing pre-release is purely numeric (`rc.N`, etc.). Otherwise (alphanumeric like `rc1`, or `alpha`, ...) it is an error
- **`--pre PRE`**: overwrite the pre-release entirely with PRE (whether or not there was one, and going backwards is allowed)
- **`--no-pre`**: remove the pre-release (no-op if there was none)

### Supported file formats

Detection is based on the path and a confidence rank. For each FILE, rules are tried from the highest confidence down; if a high-confidence rule's path pattern matches but no version can be extracted (e.g. a `marketplace.json` without `.metadata.version`), the next rule is tried. The confidence-1 fallback rules accept generic extensions such as `*.json` / `*.yaml` / `*.toml`.

| Confidence | Pattern | Format | Version location | Name location |
|---|---|---|---|---|
| **3** (path-pinned) | `.claude-plugin/marketplace.json` | JSON | `$.metadata.version` | `$.name` |
| **3** | `.claude-plugin/plugin.json` | JSON | `$.version` | `$.name` |
| **3** | `package.json` | JSON | `$.version` | `$.name` |
| **3** | `package-lock.json` (npm 7+) | JSON | `$.version`, `$.packages[""].version` | `$.name`, `$.packages[""].name` |
| **3** | `Cargo.toml` | TOML | `[package].version` (tried first) → `[workspace.package].version` | `[package].name` (tried first) → `[workspace.package].name` |
| **3** | `pyproject.toml` | TOML | `[project].version` (tried first) → `[tool.poetry].version` | `[project].name` (tried first) → `[tool.poetry].name` |
| **3** | `mojoproject.toml` | TOML | `[workspace].version` | `[workspace].name` |
| **3** | `project.pbxproj` (Xcode) | pbxproj | every `MARKETING_VERSION = ...;` (updated together) | — |
| **3** | `Info.plist` (Apple plist) | xml | `<key>CFBundleShortVersionString</key>` | — |
| **3** | `pom.xml` (Maven) | xml-element | `/project/version` | `/project/artifactId` |
| **3** | `moon.mod` (MoonBit) | text + regex | `version = "..."` | `name = "..."` |
| **3** | `moon.mod.json` (MoonBit) | JSON | `$.version` | `$.name` |
| **3** | `VERSION` | text (no regex) | (the file content) | — |
| **2** (basename) | `marketplace.json` in any directory | JSON | `$.metadata.version` (tried) | `$.name` |
| **2** | `plugin.json` in any directory | JSON | `$.version` (tried) | `$.name` |
| **2** | `v.mod` (V) | text + regex | `version: '...'` | `name: '...'` |
| **2** | `build.zig.zon` (Zig) | text + regex | `.version = "..."` | — |
| **2** | `mix.exs` (Elixir) | text + regex | `version: "..."` | — |
| **2** | `build.sbt` (Scala) | text + regex | `version := "..."` | — |
| **2** | `build.gradle` (Gradle Groovy) | text + regex | `version = '...'` / `version "..."` | — |
| **2** | `build.gradle.kts` (Gradle Kotlin DSL) | text + regex | `version = "..."` | — |
| **1** (fallback) | `*.json` | JSON | `$.version` | `$.name` |
| **1** (fallback) | `*.yaml` | YAML | `.version` (top level) | `.name` |
| **1** (fallback) | `*.yml` | YAML | `.version` (top level) | `.name` |
| **1** (fallback) | `*.toml` | TOML | `version` (top level) | `name` |
| **1** (fallback) | `*.xcconfig` (Xcode) | text + regex | `MARKETING_VERSION = ...` | — |
| **1** (fallback) | `*.podspec` (CocoaPods) | text + regex | `s.version = '...'` / `spec.version = "..."` | `s.name` / `spec.name` |
| **1** (fallback) | `*.nimble` (Nim) | text + regex | `version = "..."` | — |
| **1** (fallback) | `*.gemspec` (Ruby) | text + regex | `s.version = '...'` / `spec.version = "..."` | `s.name` / `spec.name` |
| **1** (fallback) | `*.cabal` (Haskell) | text + regex | `version: ...` (at line start) | `name: ...` |
| **1** (fallback) | `*.spec` (RPM) | text + regex | `Version: ...` (capital V) | `Name: ...` |
| **1** (fallback) | `*.csproj` / `*.fsproj` / `*.vbproj` (.NET MSBuild) | xml-element | `/Project/PropertyGroup/Version` | — |

Unsupported files (e.g. `README.md`, `Cargo.lock`) fail with `unsupported file: <path>`. Adding a format only takes one more row in the rule table (plus one format-specific function if needed), and there is no `--pattern`-style regex flag.

The YAML / TOML fallbacks look only at **top-level keys**. A `version` inside a section or a nested mapping is intentionally not picked up. For `Cargo.toml` / `pyproject.toml` / `mojoproject.toml`, the confidence-3 rules take precedence and look inside their sections. Multi-document YAML (`---` separators) reads only the first document. These fallbacks also print the fallback hint (suppressible with `--no-hint`).

The `pyproject.toml` rule tries PEP 621's `[project].version` first, then Poetry's `[tool.poetry].version`. When a file has both, only the first match, `[project].version`, is rewritten. The `mojoproject.toml` rule reads and writes `[workspace].version` directly. Both rewrite only inside the TOML section, so the quote style, surrounding sections, and comments are kept.

The `Cargo.toml` rule likewise tries locations in order: a single crate's `[package].version` first, and in a workspace root without `[package]`, `[workspace.package].version` (the value member crates inherit via `version.workspace = true`). In a member crate that declares both, the crate's own `[package].version` wins. Which one matched (`[package].version` or `[workspace.package].version`) is shown in the diagnostic label (`<file>:<path>`) on a mismatch or a parse error.

The `text + VersionRegex` rules ([DR-0030](./docs/decisions/DR-0030-format-regex-to-text-unification.md)) cover manifests whose version is written as one line of source code (moon.mod / v.mod / build.zig.zon / mix.exs / build.sbt / build.gradle / build.gradle.kts / xcconfig / podspec / nimble / gemspec / cabal / spec). Only the **first match** is read or rewritten, and the quote style and any trailing comment on the version line are kept.

The two Xcode rules handle several versions inside one file together. `project.pbxproj` (Xcode's OpenStep plist format) reads and writes **every `MARKETING_VERSION = ...;` line** at once, and if the values disagree, reports them as a column-aligned `version mismatch:` with `<file>:line:N` labels. `Info.plist` (XML plist) reads and writes the `<key>CFBundleShortVersionString</key><string>...</string>` pair while keeping the DOCTYPE, indentation, attribute order, and other keys byte-for-byte. The Xcode 11+ default `<string>$(MARKETING_VERSION)</string>` cannot be read as SemVer, so it fails with `invalid version "$(MARKETING_VERSION)"` (exit 2). The real value lives in `project.pbxproj`, so pass that file as well. `CFBundleVersion` (the build number) is not SemVer and is not handled (it is usually filled in by CI).

#### Backup-suffix fallback

A path that matches no rule directly is retried against the rule table after **stripping one backup-style suffix** from the end of the basename. The confidence of the rule that matches is lowered by one step (3→2, 2→1, 1→1), and a `hint:` line is printed on stderr so you can see how the file was resolved. With multiple suffixes (`Cargo.toml.bak.20260510`), **only the last one** is stripped (not repeated).

| Suffix | Example | Resolved as |
|---|---|---|
| `.bak` / `.backup` / `.orig` / `.tmp` / `.old` | `Cargo.toml.bak` | the `Cargo.toml` rule (confidence 2) |
| `.YYYYMMDD` (8 digits) | `package.json.20260510` | the `package.json` rule (confidence 2) |
| `.YYYYMMDD_HHMMSS` (8 digits + `_` + 6 digits) | `Chart.yaml.20260510_120000` | the `*.yaml` fallback (confidence 1) |
| trailing `~` (Emacs / vi, ...) | `Cargo.toml~` | the `Cargo.toml` rule (confidence 2) |

```bash
$ bump-semver get Cargo.toml.bak
hint: Cargo.toml.bak matched as Cargo.toml rule (suffix .bak stripped); use --no-hint to suppress
1.2.3
```

Template-style suffixes (`.template` / `.example` / `.sample` / `.dist`) are **intentionally not stripped**. Their content is often a placeholder, and silently treating them as real manifests would be more dangerous than the `unsupported file:` error. To read from a template, copy it under a backup-style suffix (`cp Cargo.toml.template Cargo.toml.tmp`).

The suffix hint also starts with `hint:` and is suppressed by `--no-hint` / `-q` / `-qq` like the fallback hint. When both are printed (`unknown.json.bak` → strip `.bak` → the `*.json` fallback), the suffix hint comes first.

The `package-lock.json` rule is for npm 7+ lockfiles (v2 / v3) and reads and writes `$.version` and `$.packages[""].version` together. Dependency entries (`$.packages["node_modules/..."]`) are never rewritten, even if their value happens to be the same. A lockfile v1 (npm 5 / 6), which has no `$.packages[""]`, does not fit this rule and is handled by the `*.json` fallback, which reads only the top-level `$.version` (the fallback hint is printed).

### Custom rules (`--define-rule`)

For input files that are not in the built-in table, an extraction rule can be defined on the command line ([DR-0029](./docs/decisions/DR-0029-cli-user-defined-rule-phase1.md)). `--define-rule <PATTERN>` starts a rule block, and the rule-body flags that follow belong to that block until the next `--define-rule`:

| Flag | Meaning |
|---|---|
| `--format <FMT>` | `text` / `json` / `yaml` / `toml` / `xml`. `xml` looks up the last path segment both as a child element and as an attribute (same value = ok, different values = ambiguous) |
| `--version-path <DOTPATH>` | Required for `json` / `yaml` / `toml` / `xml`: where the version lives (e.g. `$.version`, `.plugin.version`, `.packages[""].version`; for xml, start at the root element: `project.version`) |
| `--version-regex <PATTERN>` | Required for `text`: a regex that extracts the version. The first capture group is used as the version (no capture group is an error), and it must match exactly once in the file (0 or 2+ matches is an error). With `json` / `yaml` / `toml` / `xml` it can be combined with `--version-path` to cut the version out of the value found there |
| `--name-path` / `--name-regex` | Package-name extraction (optional; same shape as the version flags) |

`PATTERN` is an absolute path, a relative path, a basename, or `glob:<pattern>`. The strength of a match is scored (absolute 5 / relative 3 / basename 2 / glob 1), and the most specific rule is used. Rule-body flags placed **before** the first `--define-rule` become the default for every input file not covered by a named block. CLI rules always take precedence over the built-in rules, and a CLI rule that cannot extract a version is an error (it never silently falls back to a built-in rule). Available with `get`, `compare`, and the bump actions (including `--write`).

```bash
# Read the version from a tool-specific JSON field
bump-semver get plugin.json --define-rule plugin.json --format json --version-path '$.meta.version'

# A text file whose version follows a custom prefix
bump-semver patch app.conf --write --define-rule app.conf --format text --version-regex 'VERSION=([0-9.]+)'
```

### Multiple INPUTs: consistency check

Multiple INPUTs are handled as one unit. The versions of all INPUTs must already agree. What happens when they do not depends on the action ([DR-0023](./docs/decisions/DR-0023-n-arg-extension.md)):

- `get`: exit 1, with a column-aligned `version mismatch:` listing on stderr (`name mismatch:` when the package names differ). It is treated as a false predicate, and all inputs are treated as equals. The listing has no leading `bump-semver: `
- Bump actions (`major` / `minor` / `patch` / `pre`): exit 2, with a `bump-semver: version mismatch:` / `bump-semver: name mismatch:` listing on stderr (the inputs disagree, so the action refuses to run)

Detected package names are checked for agreement just like versions, which prevents accidentally bumping files from a different project together. Names are never written back.

```bash
bump-semver patch package.json package-lock.json --write
bump-semver get   .claude-plugin/plugin.json .claude-plugin/marketplace.json package.json
bump-semver patch 1.2.3 a.json b.json --write   # give the "current value" as a VER to check agreement, write the result to a and b
```

`get` with multiple INPUTs works as a consistency check in CI (no `--write` needed; it only checks that every version agrees). A `vcs:REV` without a FILE is expanded for each of the other FILE arguments, so `get a b vcs:main@origin` compares four sources (`a`, `b`, `vcs:main@origin:a`, `vcs:main@origin:b`).

With `--write`, **only FILE inputs** are written back. VER / stdin inputs are reference values used to check agreement. `--write` without any FILE input is an error (`--write requires at least one FILE`).

### stdin pipe

When stdin is a pipe **and the only INPUT is a single FILE**, that FILE is used as a name hint and its content is read from stdin. If the pipe is empty (e.g. a CI runner connects a FIFO with no writer to a step's stdin), the FILE on disk is read instead, and `--write` works as usual. With multiple INPUTs, the stdin pipe is ignored. This is useful for reading the version at another revision without checking the file out:

```bash
jj file show -r v0.1.0 Cargo.toml | bump-semver get Cargo.toml
```

Writing `-` as an INPUT reads one VER line from stdin (it can be mixed with FILE inputs):

```bash
echo 1.2.3 | bump-semver compare eq Cargo.toml -
```

### Examples

```bash
bump-semver patch Cargo.toml --write              # bump and write back, print the new version
bump-semver minor package.json                    # bump in memory and print the new version (file unchanged)
bump-semver get .claude-plugin/plugin.json        # the current version
bump-semver patch 1.2.3                           # 1.2.4 (VER given directly)
bump-semver patch v1.2.3                          # v1.2.4 (prefix kept)
bump-semver minor version_1_2_3                   # version_1_3_0 (prefix and separator kept)
bump-semver pre 1.2.3-rc.0                        # 1.2.3-rc.1 (counter advanced)
bump-semver pre 1.2.3 --pre rc.0                  # 1.2.3-rc.0 (overwritten)
bump-semver patch 1.2.3-rc.0 --pre rc.0           # 1.2.4-rc.0 (bump, then re-attach the pre-release)
bump-semver patch 1.2.3-rc.0 --no-pre             # 1.2.4 (drop the pre-release and bump)
bump-semver compare lt 1.2.3-rc.1 1.2.3           # exit 0 (rc < release)
bump-semver compare eq .claude-plugin/plugin.json .claude-plugin/marketplace.json package.json   # consistency check across 3 files
bump-semver get   Cargo.toml --json               # JSON for jq
bump-semver patch Cargo.toml --json               # the bumped version broken into its parts
bump-semver compare gt Cargo.toml 'vcs:latest-tag()'  # above the latest tag? (one line, as an input)
LATEST=$(bump-semver vcs get latest-tag); bump-semver compare gt Cargo.toml "$LATEST"  # the same, capturing into a variable first
bump-semver compare lt Cargo.toml vcs:origin/main      # behind the remote main? (pull needed?)
```

### JSON output (`--json`)

`get` and the bump actions (`major` / `minor` / `patch` / `pre`) accept `--json`. `bump-semver --version --json` and `--json` on `vcs get latest-tag` / `vcs get latest-release` use the same format. The output is one line of JSON ending with a newline, ready to pipe into `jq`. `compare` does not accept `--json`, because its answer is the exit code.

```bash
bump-semver get Cargo.toml --json
# {"name":"my-pkg","version":"1.2.3","semver":"1.2.3","major":1,"minor":2,"patch":3,"pre":null,"pre_id":null,"pre_rest":null,"build_metadata":null,"build_id":null,"build_rest":null}

bump-semver patch v_1.2.3-rc.1+build.42 --json
# {"name":null,"version":"v_1.2.4","semver":"1.2.4","major":1,"minor":2,"patch":4,"pre":null,...}
```

| Field | Type | Content |
|---|---|---|
| `name` | string \| null | The package name taken from a FILE (e.g. `$.name` of `package.json`). null for VER / stdin inputs |
| `version` | string | In the input's format (prefix and body separator kept) |
| `semver` | string | Strict SemVer 2.0.0 form (prefix removed, body separator normalized to `.`) |
| `major` / `minor` / `patch` | int | The numeric parts |
| `pre` | string \| null | The pre-release identifiers joined with `.` (e.g. `"rc.1"`); null when absent |
| `pre_id` / `pre_rest` | string \| null | `pre` split at the first `.`; `pre_rest` is null when there is no `.` |
| `build_metadata` | string \| null | The build metadata identifiers joined (e.g. `"build.42"`); null when absent |
| `build_id` / `build_rest` | string \| null | Split at the first `.`, like `pre` |

The CLI only **breaks the structure down**. It makes no semantic judgments such as "can this counter be advanced" (for that, run `bump-semver pre VER` and look at the exit code).

### vcs: input

A positional argument that starts with `vcs:` is read from the VCS (jj or git). Drift checks before a release, or comparisons such as "did I bump past the latest tag?", can be written in one line, without a pipe like `jj file show | bump-semver compare lt - ...`.

```bash
# Did I bump past the latest release tag? (one line, as an input)
bump-semver compare gt Cargo.toml 'vcs:latest-tag()'

# Am I behind the remote main?
bump-semver compare lt Cargo.toml vcs:origin/main

# Did the version change since the previous commit?
bump-semver compare eq Cargo.toml vcs:HEAD~1            # FILE borrowed from the other input
bump-semver compare eq Cargo.toml vcs:HEAD~1:Cargo.toml # explicit form

# Get another repository's latest release tag
bump-semver compare ge 0.0.13 'vcs:latest-tag(kawaz/pkf-tasks)'  # is the pinned version up to date?
# Or: bump-semver get 'vcs:latest-release(kawaz/pkf-tasks)' (GitHub Releases, needs gh)
```

| Form | Meaning |
|---|---|
| `vcs:REV[:FILE]` | Read `<FILE>` at `<REV>` from the VCS. The first `:` belongs to the `vcs:` prefix; the second `:` separates REV from FILE. When FILE is omitted, it is borrowed from the first sibling input in argv order (a FILE, or a `vcs:REV:FILE`) |
| `vcs:latest-tag([REPO])` | The largest stable SemVer tag of the cwd repository (`REPO` omitted) or of an external repository (`owner/repo` shorthand / URL). Pre-releases are always excluded. To include pre-releases or get JSON, use [`vcs get latest-tag`](#vcs-subcommands) |
| `vcs:latest-release([REPO])` | The largest stable GitHub Release (drafts excluded). Requires the gh CLI. Same constraints as `vcs:latest-tag()` |

> The latest tag / Release can be obtained in two ways: the one-line inputs above (which return a single value), and the [`vcs get latest-{tag,release}`](#vcs-subcommands) subcommands, which have options.

**VCS detection** (in priority order):

1. The `--vcs jj|git` flag (`auto` / unset falls through)
2. A `.jj` directory in the cwd or a parent → jj
3. A `.git` directory → git
4. Otherwise → error (`not a git or jj repository`)

When both `.jj` and `.git` exist (jj's colocated setup, for example), **jj wins**, because jj's revset language can express more than git's ref syntax.

**`--write` cannot be combined with `vcs:`**. There is no way to write back into the VCS content (it would require commit / amend, which is out of scope). Combining them fails with `--write cannot be used with vcs: inputs (vcs: is read-only)`.

**`bump-semver` never runs `git fetch` / `jj git fetch` automatically**. If `vcs:origin/main` is out of date, you get the VCS error or the old value as is. In CI, fetch first and then call bump-semver.

For CI scripts that should not depend on the VCS, use forms that work on both jj and git (`origin/main` (automatically translated to `main@origin` on jj) / commit hashes). For "the latest release tag", use [`vcs:latest-tag()`](#vcs-input) (an input, one line) or [`vcs get latest-tag`](#vcs-subcommands) (a subcommand, with options). jj / git detection works the same as for `vcs:` inputs.

### cmd: input

`cmd:<shell-command>` is a read-only input that runs `<shell-command>` via `bash -c` and reads the first non-empty stdout line as VER. A leading `v` is removed, and the value is parsed as SemVer 2.0.0.

```bash
# Does the built binary's --version output match the VERSION file?
bump-semver compare eq VERSION 'cmd:./bin/mytool --version'

# Get the version of an external tool (somewhere the VCS tag list can't reach)
bump-semver get 'cmd:brew info --json mytool | jq -r .[0].installed[0].version'

# It can also be compared with the result of another bump-semver call
LATEST=$(bump-semver vcs get latest-tag)
bump-semver compare gt 'cmd:bump-semver get Cargo.toml' "$LATEST"
```

| Form | Meaning |
|---|---|
| `cmd:<shell-command>` | Run via `bash -c <shell-command>` and take the first non-empty stdout line. A leading `v` is removed and the rest is parsed as SemVer. A non-zero exit code, empty stdout, or a parse failure is an error (the child's stderr is included). **Read-only** (cannot be combined with `--write`, like `vcs:`) |

**`--write` cannot be combined with `cmd:`** (same as `vcs:`). There is no notion of writing back to a command's output.

**Trust boundary**: an arbitrary shell command is executed, so when using it in CI or automation scripts, the caller is responsible for building a safe command string. Never concatenate external input (environment variables, argv, ...) into a `cmd:` string.

### Error message format

Errors are printed on stderr as a single line, `bump-semver: <reason>`. Filtering with grep is anticipated, and the format differs by where the input came from (VER / FILE).

**VER origin** (a semver string given as a positional argument or through stdin):

```
bump-semver: rc1 is not incremental, use --pre PRE
bump-semver: 1.2.3 does not have a pre-release, use --pre PRE
```

**FILE origin** (a version read from a file): prefixed with the file path and the version's location in the file.

```
bump-semver: Cargo.toml:[package].version=1.2.3-rc1: rc1 is not incremental, use --pre PRE
bump-semver: package.json:$.version=1.2.3: 1.2.3 does not have a pre-release, use --pre PRE
```

**Mismatch errors** (multiple INPUTs disagree): listed vertically with aligned columns. With `get`, there is no leading `bump-semver: `.

```
bump-semver: version mismatch:
  Cargo.toml:[package].version = 1.2.3
  package.json:$.version       = 1.2.4
  <argv>                       = 1.2.3-rc.1
```

Origin labels: `<file>:<path>` (FILE origin) / `<argv>` or `<argv:N>` (positional VER) / `<stdin>` (via `-`).

### Exit codes

- `0` — success / predicate true
- `1` — predicate false, or a disagreement:
  - `compare` (failing pairs on stderr)
  - a version / name mismatch in `get` (listing on stderr)
  - `vcs is` (nothing on stderr)
  - a diff under `vcs diff -q` (nothing on stderr)
  - stale / missing / untracked under `vcs outdated`, or a literal FROM that matched nothing under `--strict`
- `2` — error (parse failure, a version / name mismatch in a bump action, unsupported file, options that cannot be combined, IO error, usage errors such as an unknown `vcs` subcommand / key)
- `3` — VCS subprocess error (`vcs` subcommands only: outside a repository, git / jj failed, nothing found by `vcs get latest-tag` / `latest-release`)
- `4` — ambiguous answer or integrity violation (`vcs` subcommands only):
  - `vcs get current-branch`: DETACHED HEAD, no bookmark at the head, or multiple bookmarks at the same head
  - `vcs get repository` / `repository-url`: no single remote can be chosen
  - `vcs get default-branch-path`: no worktree has the default branch checked out
  - `vcs tag push`: the existing tag points at a different rev
- `5` — non-fast-forward (`vcs` subcommands only):
  - `vcs push`: the remote rejected the push (fetch and integrate, then retry)
  - `vcs promote` / `vcs bookmark set`: the move would go backwards or sideways
  - Also 5 for `vcs get default-branch-path` when several worktrees have the default branch checked out and no single one can be chosen

## Shell completion

```bash
bump-semver completion <bash|zsh|fish|powershell>
```

Generates a completion script for the given shell (see `bump-semver completion <shell> --help` for installation steps). For example: `bump-semver completion zsh > "${fpath[1]}/_bump-semver"`.

## Features

Current features:

- **Bump / read / compare**: `major` / `minor` / `patch` / `pre` / `get`, plus `compare` with 5 kinds × 4 precisions = 20 operators.
- **Format detection by basename**: TOML / JSON / YAML / XML manifests and many text + regex formats (Cargo / npm / PEP 621 / Maven / Gradle / .NET / Xcode / MoonBit, and more), with a backup-suffix fallback.
- **Custom rules**: `--define-rule` for input files that are not in the built-in table.
- **Flexible inputs**: FILE / raw VER / `-` (stdin) / `vcs:` (read from jj or git) / `cmd:` (read from a shell command) / `glob:` / `file:`.
- **`vcs` subcommands**: helpers that hide the differences between git and jj (`get` / `is` / `diff` / `commit` / `fetch` / `push` / `bookmark set` / `promote` / `sync` / `tag push` / `tag delete` / `outdated`).
- **JSON output** (`--json`) and shell completion for bash / zsh / fish / powershell.

The full version-by-version history is in [CHANGELOG.md](./CHANGELOG.md). For design decisions see [docs/decisions/](./docs/decisions/); for items under consideration see [docs/ROADMAP.md](./docs/ROADMAP.md).

## Need a format that isn't built in?

There are two ways:

- **Don't wait** — define the extraction yourself with [`--define-rule`](#custom-rules---define-rule). It works right away.
- **Make it built in for everyone** — open a [Built-in format request](https://github.com/kawaz/bump-semver/issues/new?template=format-request.yml). See [CONTRIBUTING.md](./CONTRIBUTING.md) for the scope and PR guidelines.

## License

[MIT](LICENSE)
