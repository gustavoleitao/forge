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
  - `init.go` — the `init` command's `RunE`, plus `isGitRepo`/`gitCloneSSH` helpers (plain `git`, not `glab` — forge never creates remote repos, only clones existing ones). Also `configureGitLabTarget`, which asks for (or offers to update) the GitLab project used by `forge spec publish`.
  - `init_forgemd.go` — `generateForgeMD`: clones each module, reads its `CLAUDE.md`/`AGENTS.md`, and calls `claude.Generate` to synthesize `FORGE.md`.
  - `spec_publish.go` — `spec publish <slug>` command: builds an issue title/body from `spec.md` (+ a "Especificação técnica" section from `design.md`, when it exists — `plan.md` is never published, it's implementation-only material for whoever picks up the issue) and creates/updates a GitLab issue via `internal/gitlab`. Idempotent: the created issue's IID/URL is persisted to `specs/<slug>/gitlab.yaml`, so re-running `publish` updates that same issue instead of creating a new one.
  - `spec_implement.go` — `spec implement <slug>` command: requires `plan.md` to already exist. Detects which configured modules the plan affects (`detectAffectedModules`, a Claude call with JSON-Schema-constrained output, same mechanism as the interview loop below), lets the user confirm or fall back to a manual `huh.MultiSelect` (`promptModuleSelection`, in `prompts.go`), then — after one more explicit confirmation — runs one Claude session per affected module **sequentially**, rooted in that module's sibling clone, with `PermissionMode: "acceptEdits"` (real, unattended file edits — no interview, no plan-mode read-only exploration). By **default** this is a real interactive Claude Code TUI session (`claude.RunIn`, terminal handed off entirely — same underlying mechanism as `Run`/`RunWithPrompt`, just with a working directory), and the command pauses with a `promptConfirm` between modules so there's room to review before continuing. The `--silent` flag switches to the original non-interactive mode instead (`claude.Converse`, output captured and summarized, no pauses between modules) — this is the project's first Cobra flag. Either way, a per-module note ends up in `specs/<slug>/implement/<module-name>.md` (the real Claude-generated summary in `--silent` mode; just a "review with `git diff`" pointer in interactive mode, since there's no captured output to summarize).
- **`internal/claude/`** — wraps the `claude` CLI as a subprocess. `Run`/`RunWithPrompt` inherit stdio for interactive sessions; `RunIn(dir string, args ...string)` is the same but with an explicit working directory (`cmd.Dir`) — `Run` is just `RunIn("", args...)`. `Generate` runs `claude -p` non-interactively, piping the prompt via stdin (avoids `ARG_MAX` issues with large prompts) and capturing stdout as plain text. `ConverseOptions.Dir`, if set, becomes the spawned `claude` process's working directory — the non-interactive (`--silent`) counterpart to `RunIn`, as opposed to `AddDirs`, which only grants *read* access to extra directories while staying rooted in the forge repo.
- **`internal/gitlab/`** — wraps the `glab` CLI. `Available`/`Auth` back the optional dependency check; `CreateIssue`/`UpdateIssue` shell out to `glab issue create`/`glab issue update` for `forge spec publish`, parsing the issue URL/IID out of the command's output. There is no repo-creation/lookup logic (that was removed — see below).
- **`internal/config/`** — persists `.forge/config.yaml` (`InitializedAt`, `Modules` — each a `{Name, SSH}` pair, and an optional `GitLab` — `{Project}`, the GitLab project path specs get published to) via `Save`/`Load`. `UpsertModule` dedupes by name (case-insensitive). This package has no knowledge of `FORGE.md` generation; it only owns the structured module/config list.
- **`prompts/`** (repo root, not under `internal/` — deliberately, for maximum visibility to whoever edits prompt wording) — every prompt's instruction text lives here as a standalone `.md` file, embedded into the binary at build time via `//go:embed *.md` (`prompts.go`). Editing a `.md` and running `go build` is the whole workflow — no on-disk override at runtime, consistent with `forge` shipping as a single binary (see `.goreleaser.yaml`). `Render(name string, data any) (string, error)` executes the named template (`text/template` — never `html/template`, which would escape `<`/`>`/`&` in code/contracts pasted into a prompt) against `data`; named constants (`prompts.SpecInterview`, `prompts.DesignFinal`, etc.) avoid magic filename strings at call sites. Each `cmd/spec_*.go`/`init_forgemd.go` `buildXPrompt` function just assembles a small local data struct and calls `prompts.Render` — the dynamic content (spec/design/plan text, module lists, FORGE.md) stays in Go; only the static instructional wording lives in the `.md` files. JSON Schemas for structured Claude output (`interviewSchema`, `affectedModulesSchema`, `moduleOrderSchema`) are *not* here — they're technical output contracts, not natural-language prompt wording, and stay as Go consts in `cmd/`.

### The `forge init` flow

1. Dependency check: Claude Code is **required** (it drives all AI-assisted steps); GitLab CLI is **optional** (only used for its own `auth status`, informationally — nothing in the current flow calls `glab` to create or resolve repos).
2. Ensure we're inside a git work tree (`git rev-parse --is-inside-work-tree`). If not, prompt for a target directory name and an SSH URL of an **already-existing** repo, then `git clone` it and `os.Chdir` into it. `forge` never runs `glab repo create` — repo creation is left to the user.
3. Load/create `.forge/config.yaml`. `configureGitLabTarget` then always runs (independent of the module wizard below): if `cfg.GitLab` is already set, show the current project and ask whether to change it; otherwise ask for the GitLab project path specs should be published to (`forge spec publish` needs this — see below). This step doesn't require `glab` to be installed, only to actually publish later.
4. If `FORGE.md` already exists, show the currently-registered modules and ask whether to add/update before re-entering the module wizard (avoids forcing the full flow on a routine re-run).
5. Module collection loop: one question at a time (name, then SSH — deliberately *not* a combined form, so it reads as a step-by-step guide rather than a form), `Ctrl`-confirmed to add another, upserting into `cfg.Modules` and persisting after each module.
6. `generateForgeMD`: for each module, clone it into the **sibling directory** of the current one (`../<module-name>`, skipped if already present) and read its `CLAUDE.md` (falling back to `AGENTS.md`). **Missing both is a fatal error that aborts the whole command — no partial `FORGE.md` is ever written.** All module contents are concatenated into one prompt and sent to `claude.Generate`, instructing it to synthesize one section per module (description, functioning, relevant aspects) with no extra chatter. The response commonly comes wrapped in a ` ```markdown ` fence despite being told not to — `stripMarkdownFence` strips that before writing `FORGE.md`.

### GitLab publishing (`forge spec publish`)

A GitLab issue always belongs to a single project — there's no such thing as a "group issue" (that would require Epics, a separate GitLab Premium feature). A *group* issue board just aggregates the issues of every project under that group automatically. So `GitLabConfig` only stores one fixed project path (`cfg.GitLab.Project`) — that single project satisfies both a project-level board and a group-level board, with no separate "target type" needed anywhere in the code.

### Implementing a plan (`forge spec implement`)

`forge spec implement <slug>` is the only `spec` command that actually writes code — every other step (`create`/`design`/`plan`/`publish`) only ever produces Markdown/GitLab content. It requires `plan.md` to already exist, and runs **sequentially, one `--permission-mode acceptEdits` session per affected module**, each rooted in that module's own sibling clone — never in parallel, and always gated by an explicit `promptConfirm` before any session is launched, since this is real, unattended file editing across (potentially several) real repositories. By default each module's session is a real, interactive Claude Code TUI (`claude.RunIn`) that the developer watches (and can interrupt) exactly as if they'd run `claude` themselves, with a confirmation pause between modules; `--silent` switches back to a fully headless `claude.Converse` run with no pauses, for unattended automation. `forge` never commits or pushes anything itself, including here — same policy as everywhere else in this codebase.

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
