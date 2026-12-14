# Advent of Code

Advent of Code solutions in Go, Kotlin, Rust, Gleam, and Haskell.

## Setup

### Dev Container

On Linux or macOS, install Git, Docker, VS Code (`code` on your PATH), and its Dev Containers extension. Docker must run locally and be accessible without `sudo`.

```sh
git clone https://github.com/agusotto96/advent-of-code.git
cd advent-of-code
code .
```

Select **Dev Containers: Reopen in Container** from the Command Palette (`F1`). Your checkout is mounted directly: edits appear in your local files. Compilers and language servers are installed inside Docker.

The first build installs the tools defined in `mise.toml` and can take several minutes. Subsequent builds reuse Docker's cached layers when their inputs are unchanged. After changing tool versions, run **Dev Containers: Rebuild Container**.

Docker must allow the container user to write to the mounted checkout. Rootless Docker may require a local user configuration.

### Without Docker

Install [mise](https://mise.jdx.dev/getting-started.html), then run from the repository root:

```sh
mise trust
mise install
```

Tool versions are defined in [mise.toml](mise.toml).

Open the repository root:

```sh
mise exec -- code .
```

Install the recommended extensions when prompted.

## Tests

In the container's terminal (or after the setup without Docker), run all tests:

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
