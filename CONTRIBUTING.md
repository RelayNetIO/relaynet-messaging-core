# Contributing to RelayNet

Thank you for your interest in contributing to RelayNet! This document provides guidelines for contributing to the project.

## Code of Conduct

This project adheres to a code of conduct. By participating, you are expected to uphold this code.

## How to Contribute

### Reporting Bugs

- Check if the bug has already been reported
- Include Go version, OS, and RelayNet version
- Provide minimal reproducible example
- Include error messages and stack traces

### Suggesting Features

- Open an issue with the `feature-request` label
- Describe the use case and expected behavior
- Explain why existing solutions don't work

### Pull Requests

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Add tests for new functionality
5. Run `make test` and ensure all tests pass
6. Commit with clear, descriptive messages
7. Push to your fork
8. Open a Pull Request

## Development Setup

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/relaynet-messaging-core.git
cd relaynet-messaging-core

# Install dependencies
go mod download

# Run tests
make test

# Run linter
make lint
```

## Code Standards

- Follow Go conventions (gofmt, golint)
- Write comprehensive tests
- Add documentation for exported functions
- Keep functions focused and small
- Use meaningful variable names

## Commit Message Format

```
type(scope): subject

body

footer
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

## Testing

- All PRs must include tests
- Maintain >80% code coverage
- Include integration tests where applicable
- Test error conditions

## Questions?

Join our [GitHub Discussions](https://github.com/RelayNetIO/relaynet-messaging-core/discussions)