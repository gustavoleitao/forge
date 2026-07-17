# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```sh
go build -o forge .              # build the CLI binary
go run . init                    # run a command directly without building
go run . version
go vet ./...
gofmt -l .                       # list files needing formatting; gofmt -w to fix
goreleaser build --snapshot --clean   # local multi-platform build without publishing a release
```

There is no test suite (`go test` has nothing to run — no `_test.go` files exist yet). Verification is done by building and exercising the CLI directly (see "Testing interactive prompts" below).

## Architecture

`forge` is a Cobra-based CLI (`cmd/`) that prepares a git repository to be the "architecture hub" of a multi-repository system, producing a `FORGE.md` file that will later serve as the sole context for planning specs. It does not call an LLM API directly — it shells out to the `claude` CLI (already installed/authenticated by the user) for everything AI-related, and to `git`/`glab` for repo operations.

### Package layout

- **`main.go`** — trivial entrypoint, calls `cmd.Execute()`.
- **`cmd/`** — Cobra commands and orchestration logic. Currently just `init` (`version` is a stub). This is the only package that prints to the user or drives interactive prompts.
  - `root.go` — root command; `SilenceErrors`/`SilenceUsage` are set because `Execute()` prints the error itself and most `forge` errors are runtime/dependency errors, not flag-usage errors.
  - `deps.go` — `checkClaude`/`checkGitLab` dependency checks, shared `depCheck` struct and `printDepCheck` renderer (✓ / ✗ for required / ○ for optional).
  - `prompts.go` — generic `huh` prompt helpers (`promptText`, `promptConfirm`, `requireNonEmpty`) reused across commands.
  - `init.go` — the `init` command's `RunE`, plus `isGitRepo`/`gitCloneSSH` helpers (plain `git`, not `glab` — forge never creates remote repos, only clones existing ones).
  - `init_forgemd.go` — `generateForgeMD`: clones each module, reads its `CLAUDE.md`/`AGENTS.md`, and calls `claude.Generate` to synthesize `FORGE.md`.
- **`internal/claude/`** — wraps the `claude` CLI as a subprocess. `Run`/`RunWithPrompt` inherit stdio for interactive sessions; `Generate` runs `claude -p` non-interactively, piping the prompt via stdin (avoids `ARG_MAX` issues with large prompts) and capturing stdout as plain text.
- **`internal/gitlab/`** — wraps the `glab` CLI. Currently only `Available`/`Auth`, used for the optional dependency check; there is no repo-creation/lookup logic anymore (that was removed — see below).
- **`internal/config/`** — persists `.forge/config.yaml` (`InitializedAt`, `Modules` — each a `{Name, SSH}` pair) via `Save`/`Load`. `UpsertModule` dedupes by name (case-insensitive). This package has no knowledge of `FORGE.md` generation; it only owns the structured module list.

### The `forge init` flow

1. Dependency check: Claude Code is **required** (it drives all AI-assisted steps); GitLab CLI is **optional** (only used for its own `auth status`, informationally — nothing in the current flow calls `glab` to create or resolve repos).
2. Ensure we're inside a git work tree (`git rev-parse --is-inside-work-tree`). If not, prompt for a target directory name and an SSH URL of an **already-existing** repo, then `git clone` it and `os.Chdir` into it. `forge` never runs `glab repo create` — repo creation is left to the user.
3. Load/create `.forge/config.yaml`. If `FORGE.md` already exists, show the currently-registered modules and ask whether to add/update before re-entering the wizard (avoids forcing the full flow on a routine re-run).
4. Module collection loop: one question at a time (name, then SSH — deliberately *not* a combined form, so it reads as a step-by-step guide rather than a form), `Ctrl`-confirmed to add another, upserting into `cfg.Modules` and persisting after each module.
5. `generateForgeMD`: for each module, clone it into the **sibling directory** of the current one (`../<module-name>`, skipped if already present) and read its `CLAUDE.md` (falling back to `AGENTS.md`). **Missing both is a fatal error that aborts the whole command — no partial `FORGE.md` is ever written.** All module contents are concatenated into one prompt and sent to `claude.Generate`, instructing it to synthesize one section per module (description, functioning, relevant aspects) with no extra chatter. The response commonly comes wrapped in a ` ```markdown ` fence despite being told not to — `stripMarkdownFence` strips that before writing `FORGE.md`.

`.forge/config.yaml` and `FORGE.md` are meant to be **committed to git**, not ignored — they're real, versioned project content shared with the team, not local tool state (this repo's own `.gitignore` excludes them anyway, since they're test artifacts of `forge` being run on itself during development, not real project data).

`forge` never runs `git push` or otherwise touches the remote beyond cloning — publishing is always left to the user.

### Design history worth knowing

The architecture went through several iterations that are easy to accidentally resurrect:
- A global `~/.forge/systems/<slug>/` registry (multi-system, multi-repo bookkeeping) was built and then fully removed in favor of everything living inside the git repo itself.
- A `forge arq` command (interactive wizard collecting overview/services/integration text) was built, then removed — its data-modeling ideas (structured YAML + generated Markdown, upsert-by-name, "show current value and ask to edit") were reused when designing the current module list / `FORGE.md` generation, but the command itself no longer exists.
- Repo creation via `glab repo create` (with an auto-generated `CLAUDE.md` stub and a local `git commit`) was built and then removed in favor of clone-only, plain-`git`, no-auto-commit behavior.

If you find yourself wanting to add back "ask the user to describe the architecture" or "create a GitLab repo for them," check the CLAUDE.md/`git log`/conversation history — that direction was tried and deliberately walked back.

### Testing interactive prompts

`huh` (the TUI prompt library) requires a real TTY. Piping multiple answers into a single `TERM=dumb ./forge ...` invocation is unreliable: `huh`'s accessible-mode fields each construct their own `bufio.Scanner` over stdin, and a scanner's internal read can over-consume bytes meant for a later field, silently starving it. The reliable way to test interactive flows end-to-end is a real PTY via `expect` (`spawn ./forge ...`, then `expect`/`send` per prompt) — this is how every interactive flow in this codebase has been verified during development.
