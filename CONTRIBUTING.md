# Contributing to Tic-Tac-Toe Online

First off, thank you for considering contributing to Tic-Tac-Toe Online! It's people like you that make this project great.

## Code of Conduct

This project and everyone participating in it is governed by our Code of Conduct. By participating, you are expected to uphold this code.

## How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check the issue list as you might find out that you don't need to create one. When you are creating a bug report, please include as many details as possible:

* Use a clear and descriptive title
* Describe the exact steps which reproduce the problem
* Provide specific examples to demonstrate the steps
* Describe the behavior you observed after following the steps
* Explain which behavior you expected to see instead and why
* Include screenshots if possible

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. When creating an enhancement suggestion, please include:

* Use a clear and descriptive title
* Provide a step-by-step description of the suggested enhancement
* Provide specific examples to demonstrate the steps
* Describe the current behavior and explain which behavior you expected to see instead
* Explain why this enhancement would be useful

### Pull Requests

* Fill in the required template
* Do not include issue numbers in the PR title
* Include screenshots and animated GIFs in your pull request whenever possible
* Follow the Go coding style
* Include thoughtfully-worded, well-structured tests
* Document new code
* End all files with a newline

## Development Setup

1. Fork the repo
2. Clone your fork
3. Create a new branch: `git checkout -b my-branch-name`
4. Install dependencies: `go mod download`
5. Make your changes
6. Run tests: `go test ./...`
7. Push to your fork and submit a pull request

## Styleguides

### Git Commit Messages

* Use the present tense ("Add feature" not "Added feature")
* Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
* Limit the first line to 72 characters or less
* Reference issues and pull requests liberally after the first line

### Go Styleguide

* Follow the official [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
* Run `go fmt` before committing
* Run `golangci-lint run` to check for common issues
* Write meaningful comments
* Keep functions small and focused
* Use meaningful variable names

### Testing

* Write unit tests for all new code
* Aim for >80% code coverage
* Use table-driven tests where appropriate
* Mock external dependencies

## Project Structure

```
GoGameServer/
├── game/           # Core game logic
├── utils/          # Utility functions
├── config/         # Configuration
├── templates/      # HTML templates
├── static/         # Static assets
└── main.go         # Entry point
```

## Questions?

Feel free to open an issue with your question or reach out to the maintainers.

Thank you for contributing! 🎉
