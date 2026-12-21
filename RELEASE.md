# Release process — somo-tracker

This document describes how we ship changes from `develop` to `main`.
Follow it for every release, even as a solo developer — it keeps the
machinery exercised for when a teammate joins.

## Branch model

| Branch | Purpose | Protected? |
|--------|---------|------------|
| `main` | Production releases. Every commit = a tag + deployable artifact. | Yes |
| `develop` | Integration target for all feature work. Always green. | Yes |
| `feature/*` | New work. Branched from `develop`, merged to `develop`. | No |
| `bugfix/*` | Pre-release bugs. Branched from `develop`, merged to `develop`. | No |
| `hotfix/*` | Urgent production fix. Branched from `main`, merged to `main` + `develop`. | Yes |
| `release/vX.Y.Z` | Stabilization branch from `develop` → `main`. | Yes |

**Never commit directly to `main` or `develop`.** Use a PR.

## Versioning

We use [SemVer](https://semver.org/): `MAJOR.MINOR.PATCH`

- `MAJOR` — breaking API / frontend changes
- `MINOR` — new features
- `PATCH` — bugfixes

## Release checklist

### 1. Create the release branch

```bash
git checkout develop
git pull origin develop --ff-only
git checkout -b release/vX.Y.Z
git push -u origin release/vX.Y.Z
```

### 2. Prepare the release

- Bump the version (e.g. `frontend/package.json`; backend if applicable).
- Update `CHANGELOG.md`, grouped by conventional commit type:
  - `feat:` → `### Features`
  - `fix:` → `### Bug Fixes`
  - `chore:` / `docs:` / `refactor:` → `### Chores`
- Run the full local compliance suite:

```bash
make compliance
```

- Run backend unit + frontend typecheck:

```bash
cd backend && go test ./...
cd frontend && pnpm typecheck
```

### 3. Open the release PR

- Base: `main`, Head: `release/vX.Y.Z`
- Title: `chore: release vX.Y.Z to main`
- Description: summarize features/fixes included
- Request review (self-approve is fine while solo; required once a teammate joins)

### 4. Merge to `main`

After CI passes and the PR is approved:

```bash
gh pr merge <PR-number> --merge --delete-branch
```

or use the GitHub UI "Create merge commit".

### 5. Tag and publish

```bash
git checkout main
git pull origin main --ff-only
git tag vX.Y.Z
git push origin vX.Y.Z
```

Create a **GitHub Release** from the tag with the changelog notes.

### 6. Back-merge `main` → `develop` (critical)

So `develop` absorbs the version bump and any release-branch fixes:

```bash
git checkout develop
git pull origin develop --ff-only
git merge origin/main   # or rebase, per team preference
git push origin develop
```

### 7. Clean up

```bash
git branch -d release/vX.Y.Z  # local
# remote branch deleted by --delete-branch on merge
```

## Hotfix process (production bug)

1. `git checkout main && git pull`
2. `git checkout -b hotfix/short-description`
3. Fix + test, conventional commit `fix: ...`
4. Push, open PR to `main`
5. Merge → tag `vX.Y.Z+1` (patch) → GitHub Release
6. **Back-merge `main` → `develop`** so the fix isn't lost in the next minor release

## Sync check

Before every release, confirm `main` is an ancestor of `develop`:

```bash
git merge-base --is-ancestor origin/main origin/develop && echo "in sync"
```

If `main` has commits `develop` lacks (e.g. an unreleased hotfix), merge `main` into `develop` before cutting the release branch.

## CI expectations

- `.github/workflows/test.yml` runs on every PR and push to `main`.
- Pre-push hook (`lefthook`) runs `make compliance` locally before any push.
- Generated artifacts (`docs/swagger.json`, `frontend/src/lib/generated/api.ts`) are regenerated during `make compliance` and must be committed.
