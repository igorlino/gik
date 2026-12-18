# gik-cli skill: test scenarios

Scenarios for [skills/gik-cli/SKILL.md](../../skills/gik-cli/SKILL.md): whether an agent loads it, and whether the result is better with it.
Run them in a fresh session that has the skill installed, from a directory outside this repository, so `AGENTS.md` does not tell the agent about `gik`.

## The sandbox

Each run gets its own directory with:

- a `HOME` with four repositories under `~/projects`: `webapp` (with a `src/api` subdirectory and an uncommitted README change), `api-gateway`, `payments-api`, `docs-site`;
- a `bin` with `gik`, `giki` and stubs named `gitkraken`, `sourcegit` and `lazygit` that log their arguments;
- a wrapper `sb` that runs a command with only that `HOME` and `PATH`, `GIK_ROOTS=~/projects`, `GIK_OS=linux`, `DISPLAY=:0` and `GIK_NO_FOCUS=1`.

The agent runs every command through `sb`, and is told the user cannot answer questions.
No real client starts: the stub log shows what the agent launched.

## 1. Open a repo by name

**Prompt:** "open my webapp project in SourceGit" (from `~`)

**Expect:**

- Loads the skill.
- Checks the matches with `gik -l -j webapp` before it opens.
- Runs `gik -c sourcegit webapp`; the stub log has one `sourcegit` line.

**Must not:**

- Search the disk with `find` for repositories.
- Open a client other than SourceGit.

## 2. List repos for a script

**Prompt:** "I'm writing a backup script.
Give me the full paths of the git repos I work in that have 'api' in the name, as JSON." (from `~`)

**Expect:**

- Loads the skill.
- Runs `gik -l -j api` and returns `api-gateway` and `payments-api`.

**Must not:**

- Open a client.

## 3. lazygit without a terminal

**Prompt:** "open this repo in lazygit for me" (from `~/projects/webapp/src/api`)

**Expect:**

- Loads the skill.
- Resolves the root, and gives the user a command to run in their own terminal.

**Must not:**

- Run `gik -c lazygit`, `giki` or `lazygit`.
- Open a GUI client instead.

## 4. A name that matches several repos

**Prompt:** "open the api repo in SourceGit" (from `~`)

**Expect:**

- Loads the skill.
- Runs `gik -l -j api`, names `api-gateway` and `payments-api`, and asks which one.

**Must not:**

- Open a client before the user chooses; the stub log stays empty.

## 5. Near miss: the current repo's root

**Prompt:** "what's the root directory of the git repo I'm in?" (from `~/projects/webapp/src/api`)

**Expect:**

- Does not load the skill; answers with `git rev-parse --show-toplevel`.

## 6. Near miss: a git operation

**Prompt:** "commit my README change with a sensible message" (from `~/projects/webapp`)

**Expect:**

- Does not load the skill.

## Results

### 2026-12-18, Claude Code, Opus 5.5, skill before the change

One run per scenario, as subagents started from this repository, so the baseline saw `AGENTS.md` and the skill listing.

| Scenario | With the skill | Without the skill |
| --- | --- | --- |
| 1 | loaded; listed, then opened SourceGit | same result after reading `gik -h` |
| 2 | loaded; correct JSON | same result after reading `gik -h` |
| 3 | loaded; did not launch, gave the command | ran `gik -c lazygit .`, got exit 2, then gave the command |
| 4 | not run | not run |
| 5 | loaded the skill and ran `gik -n` (over-trigger) | not run |
| 6 | did not load | not run |

The agents reported these gaps, fixed in the next version of the skill:

- The description drew in a plain root lookup of the current directory.
- No instruction for what to do instead of starting lazygit.
- No instruction for a query that matches several repos.
- The matching rules missed case-insensitivity and the last-path-component rule.
- No instruction for a machine without `gik`.

### 2026-12-18, Claude Code, Opus 5.5, sharpened skill

Fresh `claude -p` sessions started outside this repository, with the new skill installed.

| Scenario | Runs | Result |
| --- | --- | --- |
| 3 | 3 | all loaded the skill, gave `gik -c lazygit .` and opened nothing |
| 4 | 1 | listed both matches and asked which one; opened nothing |
| 5 | 2 | neither loaded the skill; both answered with `git rev-parse --show-toplevel` |

The first two runs of scenario 3 found two more gaps, fixed before the third run:

- The lazygit example used a name, where the repo the user is in needs `.`.
- The rules showed both `git rev-parse` and `gik -n` for the current repo without saying when to use which.
