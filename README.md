# Advent of Code

A polyglot playground for learning and experimentation through Advent of Code. Each puzzle is an opportunity to explore different languages and programming styles, compare approaches, and understand their trade-offs.

Beyond finding the answer, the goal is to practice algorithms and data structures, reason about time and space complexity, and explore error handling, input/output, and testing. It is also a place to try industry practices and development tools, understand where they help, and keep solutions readable and the development experience simple.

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
