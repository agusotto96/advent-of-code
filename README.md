# Advent of Code

![Go Gopher and Rust Ferris exploring code and algorithm sketches together](docs/images/playground.jpg)

This repository is a place to learn, experiment, and have fun with programming through Advent of Code. Each puzzle offers an opportunity to try a new language, explore a different way of thinking, or take a fresh look at a familiar problem.

Getting the right answer is only part of the process. We also explore how languages influence the way we solve problems, how algorithmic choices affect performance and memory usage, and how to write clear, well-structured, reliable code. Some solutions focus on simplicity; others explore the abstractions, error handling, and attention to detail needed beyond a puzzle.

There is no single style or approach that every solution must follow. The aim is to practice, compare alternatives, understand their trade-offs, and learn when each approach makes sense.

## Setup

Install [mise](https://mise.jdx.dev/getting-started.html), then run from the repository root:

```sh
mise trust
mise install
```

Tool versions are defined in [mise.toml](mise.toml).

## Editor

The repository includes [Zed project settings](.zed/settings.json) for language support such as completion, documentation on hover, and code navigation. Install the Kotlin, Gleam, Haskell, and Lean 4 extensions; Go and Rust support is built in.

Open the repository root with the development tools available to Zed:

```sh
mise exec -- zed .
```

The language servers are provided by the tools in `mise.toml`. You can also use another editor; setup and tests do not depend on Zed.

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
mise run test:lean
```
