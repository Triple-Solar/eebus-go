# Triple-Solar/eebus-go: fork architecture

This repository is Triple Solar's fork of [enbility/eebus-go](https://github.com/enbility/eebus-go).
We use it to:

1. Ship our patches to our Go app before upstream releases them.
2. Open pull requests upstream from the same branches.

The aim is to stay as close to upstream as possible. Every patch here should either be
proposed upstream or be clearly marked as Triple Solar-specific.

## Remotes

| Remote     | URL                                          |
|------------|----------------------------------------------|
| `origin`   | https://github.com/Triple-Solar/eebus-go.git |
| `upstream` | https://github.com/enbility/eebus-go.git     |

    git remote add upstream https://github.com/enbility/eebus-go.git

## Branches

| Branch                 | Contents                                     | How it changes                              |
|------------------------|----------------------------------------------|---------------------------------------------|
| `dev`, `main`          | Exact mirror of upstream. Never our commits. | Fast-forward sync from upstream only        |
| `triplesolar` (default)| `upstream/dev` + our not-yet-merged patches  | Pull requests only, merge commits only      |
| `fix/*`, `feat/*`      | One change each, based on `upstream/dev`     | Free (force-push allowed, needed for review)|
| `ts/*`                 | Fork-only change, based on `triplesolar`     | Free; merged into `triplesolar` only        |

Our app consumes `triplesolar`.

## Workflow

### 1. Make a change

    git fetch upstream
    git switch -c fix/short-description upstream/dev
    # commit, then
    git push -u origin fix/short-description

Always branch from `upstream/dev`, **never from `triplesolar`**. Otherwise the upstream PR
picks up our other patches.

### 2. Open two PRs from the same branch

1. **Upstream:** `Triple-Solar:fix/...` → `enbility/eebus-go:dev`
2. **Internal:** `fix/...` → `Triple-Solar:triplesolar`. Merge with a **merge commit**
   (squash and rebase are disabled on this branch).

Merge commits keep the commits in `triplesolar` identical to the upstream PR.

When review feedback adds commits to `fix/*`, merge the branch into `triplesolar` again
(another internal PR), so our copy matches what upstream eventually merges. Upstream
sometimes squash-merges, so the change comes back under a different commit. Git merges
that cleanly only if both sides contain the same final content.

**Don't delete the `fix/*` branch after the internal merge.** That would close the
upstream PR. Delete it only after upstream has merged or closed it.

Note: org-owned forks can't use "Allow edits by maintainers". Upstream maintainers can't
push to our PR branches, so we apply their review feedback ourselves.

### Fork-only changes

Changes that must never go upstream (this file, fork CI tweaks) are branched from
`triplesolar`, named `ts/*`, and only get the internal PR. Keep them minimal: every
fork-only line is something we have to carry through each upstream sync.

    git switch -c ts/short-description origin/triplesolar

### 3. Sync with upstream

1. Fast-forward `dev` **and** `main`: use the **Sync fork** button on GitHub (it syncs
   one branch at a time), or as an admin:

        git fetch upstream
        git push origin upstream/dev:dev upstream/main:main

2. Open a PR `dev` → `triplesolar` and merge it with a merge commit.

To see what we still carry on top of upstream, compare content, not commits:

    git fetch upstream origin
    git diff --stat upstream/dev...origin/triplesolar

The three dots diff against the last upstream commit we synced, so upstream changes we
haven't synced yet don't show up. Drop `--stat` for the full diff. Right after a sync, this
should list only fork-only changes and patches whose upstream PRs are still open.

Don't use `git log upstream/dev..origin/triplesolar` for this. Upstream squash-merges PRs,
so our original commits never become part of upstream history and stay in that list even
after upstream merged them.

For a one-line-per-PR history of `triplesolar`:

    git log --first-parent --oneline origin/triplesolar

## Releasing for our app

Tag `triplesolar` with versions that can't collide with upstream's tags:

    v<next-upstream-patch>-ts.<n>     e.g. v0.8.1-ts.1

In the app's `go.mod`:

    replace github.com/enbility/eebus-go => github.com/Triple-Solar/eebus-go v0.8.1-ts.1

We keep `module github.com/enbility/eebus-go` in this repo's `go.mod` unchanged.
Renaming it would break every upstream PR.

Tags are immutable (see rulesets). The Go module proxy and `sum.golang.org` cache them,
so if a tag is wrong, publish a new `-ts.<n+1>` tag. Never move the old one.

If this repo is ever made private, consumers need `GOPRIVATE=github.com/Triple-Solar/*`.

## Repository settings

### Rulesets

| Ruleset                            | Target                   | Rules                                                                                              | Bypass                                |
|------------------------------------|--------------------------|----------------------------------------------------------------------------------------------------|---------------------------------------|
| `upstream mirrors (dev, main)`     | `dev`, `main`            | Restrict updates (fork sync allowed), block deletion, block force push                              | Repo admins: always                   |
| `integration branch (triplesolar)` | `triplesolar`            | Block deletion, block force push, PR required (1 approval, stale approvals dismissed, merge commits only), `Build` check must pass | Repo admins: only through a pull request |
| `immutable version tags`           | `v*` tags                | Block deletion, block updates, block force push                                                     | None                                  |

### Other settings
- Default branch: `triplesolar`.
- Merge methods: merge commits only; squash and rebase merging are **off** repo-wide (a
  backstop for the `triplesolar` ruleset). Merge commits use the PR title and description
  as their message, so `git log --first-parent` reads like a squash history.
- Auto-delete head branches: **off**, because of the upstream PR note above.
- Actions: enabled. CI (`.github/workflows/default.yml`) runs on pushes to `dev`, `main`
  and `triplesolar`, and on all PRs.

## CI notes
- We carry two changes to `.github/workflows/default.yml`:
  - `triplesolar` added to the push triggers (fork-only).
  - An explicit `permissions:` block. The fork's default `GITHUB_TOKEN` is read-only, and
    the gosec SARIF upload (part of the required `Build` check) needs
    `security-events: write`. This change is generic and can be proposed upstream; once
    upstream has it, we no longer carry it.
- If upstream edits the same lines of that file, the sync PR will conflict. Resolve it by
  keeping upstream's version and re-applying our change.
- CI runs on `dev` and `main` use upstream's workflow without our `permissions:` block, so
  the SARIF upload fails there after a sync. This is expected and blocks nothing.
- Lint runs with `--issues-exit-code=0`, so it never fails CI. Check lint output locally
  before opening upstream PRs.
- Changes made only for the fork's CI must not end up on `fix/*` branches meant for upstream.
