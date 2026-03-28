# GitHub Actions Docker Build & Push

**Date:** 2026-03-28

## Goal

Automatically build and push the scoreboard Docker image to GitHub Container Registry (ghcr.io) whenever a commit is pushed to the `master` branch.

## Workflow

**File:** `.github/workflows/docker.yml`

**Trigger:** `push` to `master` only.

**Job: `build-and-push`** on `ubuntu-latest`

### Steps

1. **Checkout** — `actions/checkout@v4`
2. **Set up BuildKit** — `docker/setup-buildx-action@v3`
   - Enables BuildKit and GitHub Actions layer caching
3. **Log in to GHCR** — `docker/login-action@v3`
   - Registry: `ghcr.io`
   - Username: `${{ github.actor }}`
   - Password: `${{ secrets.GITHUB_TOKEN }}` (auto-provided, no manual secret setup)
4. **Build and push** — `docker/build-push-action@v6`
   - Context: repo root (uses existing `Dockerfile`)
   - Tags:
     - `ghcr.io/${{ github.repository_owner }}/scoreboard:latest`
     - `ghcr.io/${{ github.repository_owner }}/scoreboard:${{ github.sha }}`
   - Cache: `type=gha` (read and write)

## Image

`ghcr.io/<github-username>/scoreboard`

## No secrets required

Authentication uses `GITHUB_TOKEN`, which GitHub automatically injects into every workflow run. The repository's package permissions allow pushes from Actions by default.

## Out of scope

- Multi-platform builds (can be added later with `platforms: linux/amd64,linux/arm64`)
- Pre-build test/lint steps
- Tag-triggered releases
