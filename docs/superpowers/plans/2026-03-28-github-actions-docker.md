# GitHub Actions Docker Build & Push Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a GitHub Actions workflow that builds and pushes the scoreboard Docker image to ghcr.io on every push to `master`.

**Architecture:** A single workflow file triggers on `master` pushes, uses Docker's official GitHub Actions to set up BuildKit, authenticate to GHCR with the auto-provided `GITHUB_TOKEN`, and build/push with two tags (`latest` and the full commit SHA). No secrets configuration required.

**Tech Stack:** GitHub Actions, `docker/setup-buildx-action@v3`, `docker/login-action@v3`, `docker/build-push-action@v6`, GHCR (`ghcr.io`)

---

### Task 1: Create the GitHub Actions workflow

**Files:**
- Create: `.github/workflows/docker.yml`

- [ ] **Step 1: Create the workflow directory**

```bash
mkdir -p .github/workflows
```

- [ ] **Step 2: Create `.github/workflows/docker.yml`**

```yaml
name: Build and push Docker image

on:
  push:
    branches:
      - master

jobs:
  build-and-push:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
      - name: Checkout
        uses: actions/checkout@v4

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Log in to GitHub Container Registry
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Build and push
        uses: docker/build-push-action@v6
        with:
          context: .
          push: true
          tags: |
            ghcr.io/${{ github.repository_owner }}/scoreboard:latest
            ghcr.io/${{ github.repository_owner }}/scoreboard:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

- [ ] **Step 3: Verify the file is valid YAML**

```bash
python3 -c "import yaml; yaml.safe_load(open('.github/workflows/docker.yml'))" && echo "VALID"
```

Expected: `VALID`

- [ ] **Step 4: Commit**

```bash
git add .github/workflows/docker.yml
git commit -m "feat: add GitHub Actions workflow to build and push Docker image to GHCR"
```

- [ ] **Step 5: Push to master and verify the workflow runs**

```bash
git push origin master
```

Then open `https://github.com/<your-username>/scoreboard/actions` and confirm the `Build and push Docker image` workflow appears and completes successfully. The image should be visible at `https://github.com/<your-username>/scoreboard/pkgs/container/scoreboard`.
