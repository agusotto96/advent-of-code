# Advent of Code

Advent of Code solutions in Go, Kotlin, Rust, Gleam, and Haskell.

## Setup

### Dev Container

On Linux or macOS, install Git, Docker and VS Code (`code` on your PATH). Docker must be running and accessible without `sudo`.

```sh
git clone https://github.com/agusotto96/advent-of-code.git
cd advent-of-code
./dev
```

`./dev` installs the Dev Containers extension if needed and opens VS Code inside the container. Your checkout is mounted directly: edits appear in your local files. Compilers and language servers are installed inside Docker.

The first setup can take several minutes. Run `./dev` again to reopen the environment. Rebuilding preserves your source files but reinstalls the tools.

Tested on Linux with rootless Docker. The launcher also selects the container user for conventional Docker, but that setup and macOS have not been tested.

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
