# Advent of Code

Advent of Code solutions in Go, Kotlin, Rust, Gleam, and Haskell.

## Setup

### Dev Container

Install Docker, VS Code and the Dev Containers extension. Docker must be accessible to VS Code without an interactive `sudo` prompt.

Run **Dev Containers: Clone Repository in Container Volume** in VS Code and enter this repository's URL. This keeps a separate working copy in a Docker volume and avoids host file permission issues with rootless Docker.

The first setup installs the tools and extensions and can take several minutes. Once connected, open `advent-of-code.code-workspace` inside the container. Changes persist in the volume; use Git to share them with other checkouts.

With Docker Desktop or rootful Docker, you can also open a local checkout and run **Dev Containers: Reopen in Container**.

### Local setup

Install [mise](https://mise.jdx.dev/getting-started.html), then run from the repository root:

```sh
mise trust
mise install
```

Tool versions are defined in [mise.toml](mise.toml).

## VS Code

Open the workspace so each language extension can find its project:

```sh
mise exec -- code advent-of-code.code-workspace
```

Install the recommended extensions when prompted.

## Tests

Run all tests:

```sh
mise run test
```

All language suites finish even if one fails. Failures are shown in the terminal and return a nonzero exit code.

Run tests for one language:

```sh
mise run test:go
mise run test:kotlin
mise run test:rust
mise run test:gleam
mise run test:haskell
```
