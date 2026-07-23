# forge

`forge` is a CLI that guides the creation of system specifications following
the **SDD (Spec-Driven Development)** methodology, with AI support.

Instead of embedding its own model integration, `forge` orchestrates
**[Claude Code](https://claude.com/claude-code)**, already installed in your
terminal: it reads each module's `CLAUDE.md`/`AGENTS.md` and uses Claude Code
to synthesize the global architectural context (`FORGE.md`). In future
iterations, that same `FORGE.md` will be the foundation for driving the
creation of specifications.

## Requirements

- [Claude Code](https://claude.com/claude-code) installed and available on `PATH` (`claude`) — required.
- [GitLab CLI](https://gitlab.com/gitlab-org/cli) (`glab`), installed and authenticated (`glab auth login`) — optional for most commands, but **required for `forge spec publish`** (it's what creates/updates the issue).
- `git` available on `PATH` — used to clone repositories and detect whether you're already inside one.

## Installation

Via Homebrew:

```sh
brew install gustavoleitao/tap/forge
```

Via install script (downloads the latest release binary):

```sh
curl -fsSL https://raw.githubusercontent.com/gustavoleitao/forge/main/install.sh | sh
```

## Usage

```sh
forge init                    # prepares the current directory to work with forge
forge spec create <slug>      # creates a new specification, via a business interview with Claude Code
forge spec design <slug>      # produces the technical design (design.md: contracts, APIs, messages), via an interview with the tech lead
forge spec plan <slug>        # produces the implementation plan (plan.md: files, classes, methods), via an interview with the tech lead
forge spec publish <slug>     # publishes spec.md + design.md as an issue on the GitLab project configured in forge init
forge spec implement <slug>   # executes plan.md, spawning a Claude Code subagent per affected module
forge version                 # prints the installed version
```

### `forge init`

1. Checks dependencies (Claude Code required; GitLab CLI optional).
2. Ensures you're inside a git repository — if not, asks for the directory
   name to create and the SSH URL of an **already-existing** repository,
   and clones it (`git clone`). `forge` never creates remote repositories.
3. Asks for the **GitLab project** specs should be published to as an issue
   (used by `forge spec publish`) — if one is already configured, shows the
   current value and asks whether to change it. A GitLab project always
   belongs to a group, and a GROUP issue board automatically aggregates the
   issues of every project under it — so a single project here already
   covers both a project-level board and a group-level board. This step
   doesn't require `glab` to be installed, only actually publishing does.
4. If `FORGE.md` doesn't exist yet (or you confirm you want to update it),
   asks, one at a time, for the name and SSH URL of each module in the
   system. For each module:
   - Clones the repository into the **sibling directory** of the current
     one (`../<name>`) — skipped if the directory already exists.
   - Reads the module's `CLAUDE.md` (or `AGENTS.md`, if there's no
     `CLAUDE.md`). **If neither exists, the process stops with an error** —
     without that source there's no way to generate `FORGE.md`.
5. Uses Claude Code to synthesize, from the content of every
   `CLAUDE.md`/`AGENTS.md` read, the **`FORGE.md`**: one section per module
   with a description, how it works, and aspects relevant to whoever plans
   changes to the system. It's the only source used afterward to plan new
   specifications.

`.forge/config.yaml` and `FORGE.md` are real project content — they should
be **committed**, not ignored, so the whole team shares the same
architectural context.

`forge` never runs `git push` — commits are entirely up to you.

### `forge spec create`

Creates a new feature specification from a **business** interview conducted
by Claude Code (never technical questions):

1. The **slug** is passed as an argument (`forge spec create <slug>`) — it's
   not asked for. It then asks for the specification type (Feature / Fix /
   Performance / Documentation), the name, and a free-text description of
   the feature.
2. If there's a `FORGE.md` in the repository, its content is added as extra
   context for the interview (if there isn't one, the interview proceeds
   without it, just with a heads-up).
3. Claude conducts the interview one question at a time, showing at each
   round how many questions are estimated to remain (an estimate, subject to
   change). It continues automatically — to end it early, press **ESC** at
   any point and the specification is generated from what's been discussed
   so far. As an extra safeguard, there's a cap of 8 questions: past that
   limit, the interview ends on its own.
4. At the end, Claude synthesizes the business specification in Markdown,
   and `forge` writes it to `specs/<slug>/spec.md`.
5. Each interview question and answer is recorded, on the spot, in
   `specs/<slug>/spec-decisions.md`.

**Running it again for the same slug** is supported: if `spec-decisions.md`
already exists, those decisions become context, and Claude itself decides
whether they're already enough (regenerating `spec.md` without asking
anything) or whether something's still missing (asking only about what's
missing, without repeating what's already been answered). If `spec.md`
already exists, `forge` warns you and asks for confirmation before updating
it.

### `forge spec design`

Produces the **technical design** of an already-created specification —
contracts, APIs, and messages, per affected service, without getting into
files, classes, or methods — from a **technical** interview with the tech
lead:

1. Requires `specs/<slug>/spec.md` to already exist (otherwise, an error
   asking you to run `forge spec create <slug>` first).
2. Clones (if needed) every module listed in `.forge/config.yaml` into the
   sibling directory of the current one, and grants Claude **read** access
   to them (`--add-dir` + `--permission-mode plan` — Claude Code's own "plan
   mode", exploration only, never writing).
3. Claude explores the modules' real code (`Read`/`Glob`/`Grep`) and
   conducts the technical interview one question at a time (affected APIs,
   data contracts, messages/events, interfaces, integrations) — same UX as
   `spec create` (estimated progress, ESC ends it early, cap of 8
   questions).
4. At the end, it writes `specs/<slug>/design.md`: one section per
   **affected** service (including, if applicable, a suggestion for a new
   service), with the **external** interface of each contract described
   concretely — REST API (route + method + body), messaging (queue/topic +
   format), or gRPC (service + schema). It never mentions files, classes, or
   methods — that's for `forge spec plan`.
5. Each question and answer of the technical interview is recorded, on the
   spot, in `specs/<slug>/design-decisions.md`.

**Running it again for the same slug** works just like `spec create`:
previous decisions in `design-decisions.md` become context, Claude decides
whether they're already enough or something's missing, and `design.md` is
regenerated from old + new decisions. If it already exists, `forge` warns
you and asks for confirmation before updating it.

### `forge spec plan`

Produces the **implementation plan** of an already-created technical design
— the files, classes, and methods involved, per affected service — from a
**technical** interview with the tech lead:

1. Requires `specs/<slug>/design.md` to already exist (otherwise, an error
   asking you to run `forge spec design <slug>` first).
2. Same **read** access to the modules as `spec design` (clones the modules
   from `.forge/config.yaml` into the sibling directory,
   `--add-dir` + `--permission-mode plan`).
3. Claude explores the modules' real code and conducts its own technical
   interview one question at a time — now at the implementation level
   (files/classes/modules to touch, methods/functions to create or change,
   migrations, configuration), treating `design.md`'s contracts as fixed,
   not up for renegotiation. Same UX as the other commands (estimated
   progress, ESC ends it early, cap of 8 questions).
4. At the end, it writes `specs/<slug>/plan.md`: one section per
   **affected** service, concrete, citing real file, class, and method names
   found during exploration.
5. Each question and answer of the interview is recorded, on the spot, in
   `specs/<slug>/plan-decisions.md`.

**Running it again for the same slug** works just like the other commands:
previous decisions in `plan-decisions.md` become context, Claude decides
whether they're already enough or something's missing, and `plan.md` is
regenerated from old + new decisions. If it already exists, `forge` warns
you and asks for confirmation before updating it.

### `forge spec publish`

Publishes the specification as a **GitLab issue**, in the project configured
via `forge init`:

1. Requires `specs/<slug>/spec.md` to already exist (otherwise, an error
   asking you to run `forge spec create <slug>` first). `specs/<slug>/design.md`
   is optional — if it doesn't exist yet, the issue goes out with just the
   business part.
2. Requires a configured GitLab project (`forge init`) and `glab`
   installed/authenticated — unlike the other commands, this is
   **required** here, not optional.
3. Builds the issue title from `spec.md` (the `# <name>` heading at the top)
   and the body from `spec.md` in full, followed — if `design.md` already
   exists — by a **"Especificação técnica"** section with `design.md`'s
   content. `plan.md` is **never** published: it's implementation material
   for whoever picks up the issue afterward, not for the board.
4. **Idempotent**: the first publish creates the issue; running it again
   for the same slug **updates that same issue** (the IID/URL is saved in
   `specs/<slug>/gitlab.yaml`) instead of creating another one.

### `forge spec implement`

Actually executes `plan.md` — the only `spec` command that edits real code
— by spawning a Claude Code session per affected module:

1. Requires `specs/<slug>/plan.md` to already exist (otherwise, an error
   asking you to run `forge spec plan <slug>` first).
2. Detects, via Claude, which modules configured in `.forge/config.yaml` are
   affected by the plan; shows the list and asks for confirmation — if you
   don't confirm (or nothing is detected), it falls back to a manual
   selection among the configured modules.
3. Orders the chosen modules by **dependency**: whenever possible, the
   module the others depend on goes first (e.g., an API before the frontend
   that consumes it), so that whatever depends on it already finds the
   contract implemented for real.
4. Asks for one final, explicit confirmation before any edit — this is a
   real action, on real repositories.
5. Runs the modules **sequentially**, never in parallel. By default, each
   module opens a **real interactive** Claude Code session (the terminal is
   handed off to it, exactly as if you ran `claude` yourself), with a
   confirmation pause between one module and the next. The `--silent` flag
   switches to a non-interactive mode with no pauses instead (the session
   runs in the background, and only each module's final summary is shown).
6. A per-module record is kept in `specs/<slug>/implement/<module-name>.md`.

`forge` never commits or pushes during this process — the changes stay in
each module's working tree for you to review (`git diff`) and decide what to
do with them.

A future `forge spec refine <slug>` will handle refining `spec.md` (the
business spec) itself — a command distinct from this one.

## Development

```sh
go build ./...
go run . version
go run . init

# local multi-platform build without publishing a release
goreleaser build --snapshot --clean
```
