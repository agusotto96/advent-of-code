# Advent of Code

This repository uses Advent of Code as a starting point to explore, practice, learn, and have fun with programming. Each puzzle is a chance to try a different language, approach a problem from another perspective, or revisit familiar ideas with a better understanding.

The interest goes beyond getting the right answer: how a language shapes the way we think, how algorithms use time and memory, and how choices in structure, abstraction, and error handling affect the quality of our code. Sometimes that means finding a simple solution; other times, it means digging into the details that make an implementation reliable enough to use beyond a puzzle.

There is no single approach that every solution needs to follow. The goal is to experiment, compare trade-offs, and develop better judgment about what makes sense for each problem.

## Setup

Install [mise](https://mise.jdx.dev/getting-started.html), then run from the repository root:

```sh
mise trust
mise install
```

Tool versions are defined in [mise.toml](mise.toml).

## Editor

VS Code is optional. The repository includes [recommended extensions](.vscode/extensions.json) and [workspace settings](.vscode/settings.json) for language support such as completion, documentation on hover, and code navigation.

Open the repository root with the development tools available to VS Code:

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
