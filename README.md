# Advent of Code

Advent of Code solutions in Go, Kotlin, Rust, Gleam, and Haskell.

## Setup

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

Run all tests from the repository root:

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
