# Changelog

All notable changes to this project are documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
project uses [Semantic Versioning](https://semver.org/).

## [2.5.0] - 2026-12-14

### Changed

- In the app, a worktree in **Has your work** (`KEEP`) can be selected with `space`, one by
  one. The clean removes it with `git worktree remove --force --force`: its changes and
  its lock go with it, and its branch stays. The plan warns in red. A worktree that became
  `KEEP` after the scan is still skipped, and `clean KEEP` is still refused.

## [2.4.0] - 2026-12-03

### Changed

- A progress bar runs at the top of the screen while a scan or the measure of the sizes
  runs. The screen stays visible during a scan, and a glint moves along the bar.
- The home screen has a bar that shows the three groups in proportion.

## [2.3.0] - 2026-11-24

### Changed

- A worktree on the default branch whose HEAD moved in the last 3 days is `REVIEW`
  ("new or moved recently"), not `SAFE`. A new worktree has nothing yet, but its owner
  is about to use it.
- A worktree whose PR is merged or closed, but whose HEAD is not in the PR head, is
  `REVIEW` ("commits after the PR"), not `LIKELY`. A branch name that was used again
  after the merge no longer looks done.

## [2.2.0] - 2026-11-05

### Changed

- `install-skill` asks where the skill goes (your user, or the current repository) and
  which agents use it, with the agents on this computer selected. It knows 13 agents:
  Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, OpenCode, Amp, Cline, Windsurf,
  Goose, Kiro CLI, Roo Code and Junie. Agents that read the same folder share one copy.
- The plan of `clean` lists the files that git ignores in each worktree it removes, such as
  `.env` and keys: `git worktree remove` deletes them too.

### Fixed

- A worktree with edits to a file marked `assume-unchanged` or `skip-worktree` was `SAFE`,
  because `git status` hides those edits, and `clean` deleted them. It is `KEEP` now.

## [2.1.0] - 2026-11-05

### Added

- `git lopper install-skill [claude|codex]` installs a skill for Claude Code and Codex.
  With it, the agent scans, shows the plan, and removes worktrees only after the user
  agrees.

## [2.0.1] - 2026-11-05

### Added

- A Sigstore signature of the checksum file in each release, made by the release
  workflow without a key. The README shows how to check a download with `cosign`.

### Changed

- Bubble Tea 2.1.1.

## [2.0.0] - 2026-11-05

Version 1 was a bash script. Version 2 is a rewrite in Go.

### Added

- Interactive terminal app: three groups (ready to remove, needs your decision, has your
  work) with the count, the size on disk and what to do for each reason; lists with the
  age and the size of each worktree, search (`/`), sort (`s`), and the next step for the
  selected worktree; a filter by repository (`r`) that also limits the clean; a clean
  plan with the space it frees; colours for light and dark terminals.
- In the app, a `REVIEW` worktree is removed only when the user selects it, and only
  while it stays `REVIEW` or becomes cleanable; `KEEP` is never removed.
- Sizes on disk, measured in the background.
- `scan`, `list` (with `--tsv`) and `clean` (with `--dry-run` and `--yes`) commands.
- Five classes: `PRUNE`, `SAFE`, `LIKELY`, `KEEP`, `REVIEW`, with PR state from `gh`.
- Safety: no `--force`, branches are kept, every worktree is checked again before
  removal. Skipped: worktrees in use by a running process, active Bloom workspaces,
  worktrees that hold another repository or worktree.
- `LIKELY` only when `HEAD` is on a remote branch or in the PR; PRs from forks are ignored.
- A missing folder is removed entry by entry, never with `git worktree prune`; a locked
  entry, or a detached one whose commits exist only there, is `KEEP`.
- A rebase, merge, cherry-pick, revert or bisect in progress is `KEEP`.
- A detached `HEAD` whose commits no branch or tag contains is `KEEP`.
- A single Go binary for macOS and Linux; it checks up to 8 worktrees in parallel.
- Prebuilt binaries for macOS and Linux (amd64, arm64), and a Homebrew formula that
  installs them.
- Go unit tests, bats end-to-end tests on real throwaway repositories, CI on Ubuntu
  and macOS.

[2.5.0]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.5.0
[2.4.0]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.4.0
[2.3.0]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.3.0
[2.2.0]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.2.0
[2.1.0]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.1.0
[2.0.1]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.0.1
[2.0.0]: https://github.com/albertovincenzi/git-lopper/releases/tag/v2.0.0
