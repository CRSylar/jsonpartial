# Contributing to jsonpartial

Thank you for your interest in contributing to jsonpartial! We welcome contributions from the community.

## How to Contribute

### Reporting Issues

If you find a bug or have a suggestion:

1. **Check existing issues** first to avoid duplicates
2. **Create a new issue** with a clear title and description
3. **Include relevant information**:
   - Go version (`go version`)
   - jsonpartial version
   - Steps to reproduce the issue
   - Expected vs actual behavior
   - Code samples if applicable

### Submitting Pull Requests

1. **Fork the repository** and create your branch from `main`
2. **Make your changes** following our coding standards
3. **Add or update tests** for your changes
4. **Ensure all tests pass**: `go test ./...`
5. **Update documentation** if needed (README.md, code comments, etc.)
6. **Commit your changes** with a clear commit message
7. **Push to your fork** and submit a pull request

#### Pull Request Guidelines

- **Title**: Clear and descriptive
- **Description**: Explain what changes were made and why
- **Reference issues**: Use `Fixes #123` or `Closes #123` to link issues
- **Keep it focused**: One feature/fix per PR
- **Stay up to date**: Rebase on `main` if needed

### Development Setup

```bash
# Clone your fork
git clone https://github.com/CRSylar/jsonpartial.git
cd jsonpartial

# Install dependencies
go mod tidy

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

### Coding Standards

#### Go Code Style

- Follow standard Go formatting (`gofmt`)
- Follow Go naming conventions
- Write clear, concise comments
- Keep functions focused and small
- Handle errors explicitly

#### Testing

- All new code must have tests
- Aim for high test coverage
- Table-driven tests preferred for multiple test cases
- Test both success and failure cases

Example test structure:
```go
func TestNewFeature(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
        wantErr  bool
    }{
        {"valid case", "input", "output", false},
        {"error case", "bad", "", true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := NewFeature(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("NewFeature() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.expected {
                t.Errorf("NewFeature() = %v, want %v", got, tt.expected)
            }
        })
    }
}
```

### Commit Message Guidelines

Use clear, concise commit messages:

- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation changes
- **test**: Adding or updating tests
- **refactor**: Code refactoring
- **perf**: Performance improvements
- **chore**: Maintenance tasks

Examples:
```
feat: Add support for map[string]struct filtering
fix: Correct embedded struct tag inheritance
docs: Update README with new examples
test: Add benchmark tests for Marshal
docs: fix typo in CONTRIBUTING.md
```

### Code Review Process

1. Maintainers will review your PR within a reasonable timeframe
2. Address any feedback or requested changes
3. Once approved, a maintainer will merge your PR
4. Your contribution will be included in the next release

## Questions?

- **Open an issue** for bug reports or feature requests
- **Email**: cristianoromaldetti@icloud.com (for private/security matters)
- **GitHub**: [@CRSylar](https://github.com/CRSylar)

## License

By contributing to jsonpartial, you agree that your contributions will be licensed under the MIT License.

---

Thank you for helping make jsonpartial better! 🎉
