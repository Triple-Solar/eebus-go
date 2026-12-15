# Triple-Solar/eebus-go: fork architecture

Triple Solar's fork of [enbility/eebus-go](https://github.com/enbility/eebus-go). We use it to
ship our patches to our Go app before upstream releases them, and to open upstream PRs from
the same branches. Stay as close to upstream as possible: every patch is either proposed
upstream or listed under [Fork-only changes we carry](#fork-only-changes-we-carry).

    git remote add upstream https://github.com/enbility/eebus-go.git

## Branches

| Branch                  | Contents                                    | Rules                                        |
|-------------------------|---------------------------------------------|----------------------------------------------|
| `dev`, `main`           | Exact mirror of upstream                    | Fast-forward sync only                       |
| `triplesolar` (default) | `upstream/dev` + our patches; the app uses this | PRs only, merge commits only; one clean commit per PR |
| `fix/*`, `feat/*`       | One change, based on `upstream/dev`         | Delete once upstream merged or rejected it   |
| `ts/*`                  | Fork-only change, based on `triplesolar`    | Internal PR only; delete after merge         |

## Making a change

    git fetch upstream
    git switch -c fix/short-description upstream/dev    # never from triplesolar

Upstream merges PRs with a merge commit and keeps every commit of the PR, and so do we.
Before opening the PRs, squash the branch to one commit (or a few self-contained ones), with
a message that explains the change: `git rebase -i upstream/dev`. No WIP, `fixup!` or
"Merge branch …" commits: they end up in both histories.

Open two PRs from the branch:

1. **Upstream:** `Triple-Solar:fix/...` → `enbility/eebus-go:dev`.
2. **Internal:** `fix/...` → `triplesolar`, merged with a merge commit.

Both then hold the same commits, so a sync after upstream merges has nothing left to merge.

Review feedback before the internal PR is merged: amend and force-push the branch. After
it is merged, don't rewrite the branch: add one self-contained commit and open another
internal PR, so `triplesolar` matches what upstream will merge. Upstream maintainers can't
push to org-fork branches, so we apply their feedback ourselves.

Don't delete a `fix/*` branch while its upstream PR is open: that closes the PR.

Fork-only changes (this file, fork CI tweaks) branch from `origin/triplesolar` as `ts/*`
and only get the internal PR. Keep them minimal and add them to the list below.

## Syncing with upstream

1. Fast-forward the mirrors (or use **Sync fork** on GitHub, per branch):

        git fetch upstream --tags
        git push origin upstream/dev:dev upstream/main:main

2. If upstream released, copy the tag (Sync fork doesn't): `git push origin vX.Y.Z`
3. PR `dev` → `triplesolar`, merged with a merge commit.

Conflicts mean upstream merged something different from our copy: take upstream's version.

**When upstream merges some of our patches**, the sync is all it takes: their merge brings
in the commits `triplesolar` already has. Then delete those `fix/*` branches. If upstream
reworked a patch before merging, its commits differ from ours but the sync still resolves to
upstream's version; our original commit stays in the history. **If upstream rejects one** we
still need, delete its branch and add it to the list below.

**What we still carry**, compared by content (commits don't work when upstream reworked a
patch):

    git fetch --multiple upstream origin
    git diff --stat upstream/dev...origin/triplesolar

Right after a sync, this should only show open upstream PRs and the list below.
One line per internal PR: `git log --first-parent --oneline origin/triplesolar`.

## Fork-only changes we carry

| Change                                    | Why                                              | Upstream                      |
|-------------------------------------------|--------------------------------------------------|-------------------------------|
| `triplesolar` in CI push triggers         | Run CI on our integration branch                 | Fork-only                     |
| `permissions:` block in CI workflow       | Fork token is read-only; gosec SARIF upload needs `security-events: write` | Proposed (`ci/workflow-permissions`); drop once upstream has it |
| This file                                 | Fork documentation                               | Fork-only                     |

## Releasing for our app

Tag name: `v<X.Y.Z+1>-ts.<n>`. `vX.Y.Z` is the latest upstream release in `triplesolar`;
`<n>` counts our releases on it, starting again at 1 when the base changes. On upstream
`v0.8.0`: `v0.8.1-ts.1`, `v0.8.1-ts.2`, …; after syncing `v0.8.1`: `v0.8.2-ts.1`. This sorts
between upstream releases (`v0.8.0 < v0.8.1-ts.1 < v0.8.1`).

To release, use GitHub **Releases → Draft a new release**: target `triplesolar`, enter the
tag name, **Generate release notes**, publish. Only release a commit whose CI passed. To
check the base: `git describe --tags --abbrev=0 --exclude='*-*' origin/triplesolar`.

Tags are immutable. If one is wrong, release the next number.

In the app's `go.mod`:

    replace github.com/enbility/eebus-go => github.com/Triple-Solar/eebus-go v0.8.1-ts.1

This replaces *every* upstream version, so sync and release soon after upstream releases.
Keep `module github.com/enbility/eebus-go` in this repo's `go.mod`: renaming it breaks every
upstream PR. If this repo is ever made private, consumers need
`GOPRIVATE=github.com/Triple-Solar/*`.

## Repository settings

| Ruleset                            | Target        | Rules                                                                 | Bypass                      |
|------------------------------------|---------------|-----------------------------------------------------------------------|-----------------------------|
| `upstream mirrors (dev, main)`     | `dev`, `main` | Restrict updates (fork sync allowed), block deletion and force push   | Repo admins: always         |
| `integration branch (triplesolar)` | `triplesolar` | Block deletion and force push; PR with 1 approval (stale dismissed), merge commits only; `Build` check | Repo admins: through a PR |
| `immutable version tags`           | `v*` tags     | Block deletion, updates and force push                                | None                        |

- Squash and rebase merging are off repo-wide: a squashed sync PR would cut `triplesolar`
  off from upstream's history. Merge commits use the PR title and description, and each PR
  brings one clean commit, so every PR is a merge commit plus one commit, like upstream.
  `git log --first-parent` gives one line per PR.
- Auto-delete head branches is off (it would close upstream PRs).

## CI notes

- If upstream changes the CI workflow lines we patch, the sync conflicts: keep upstream's
  version and re-apply ours.
- CI on `dev`/`main` runs upstream's workflow without our `permissions:` block, so its
  SARIF upload fails there. Expected; it blocks nothing.
- Lint never fails CI (`--issues-exit-code=0`). Run it locally before opening upstream PRs.
