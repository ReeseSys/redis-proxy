# Contributing Guide

Thank you for your interest in the Redis Proxy project! This document will guide you on how to contribute to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How to Contribute](#how-to-contribute)
- [Development Environment Setup](#development-environment-setup)
- [Coding Standards](#coding-standards)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Issue Reporting](#issue-reporting)
- [Feature Requests](#feature-requests)

---

## Code of Conduct

### Our Pledge

In the interest of fostering an open and welcoming environment, we as contributors and maintainers pledge to making participation in our project and our community a harassment-free experience for everyone, regardless of age, body size, disability, ethnicity, gender identity and expression, level of experience, nationality, personal appearance, race, religion, or sexual identity and orientation.

### Our Standards

**Examples of behavior that contributes to creating a positive environment**:
- Using welcoming and inclusive language
- Being respectful of differing viewpoints and experiences
- Gracefully accepting constructive criticism
- Focusing on what is best for the community

**Examples of unacceptable behavior**:
- The use of sexualized language or imagery and unwelcome sexual attention or advances
- Trolling, insulting/derogatory comments, and personal or political attacks
- Public or private harassment
- Publishing others' private information, such as a physical or electronic address, without explicit permission

---

## How to Contribute

### Ways to Contribute

You can contribute to the project in the following ways:

1. **Report Bugs**: Find and submit issues
2. **Suggest Features**: Propose new features or improvements
3. **Write Code**: Fix bugs or implement new features
4. **Improve Documentation**: Enhance documentation, correct errors
5. **Code Review**: Review other people's Pull Requests
6. **Share the Project**: Recommend the project to others

---

## Development Environment Setup

### Prerequisites

- Go 1.23.5 or later
- Git
- Redis Server (for testing)
- Code Editor (VS Code or GoLand recommended)

### Setup Steps

1. **Fork the project**

Visit the project page and click the "Fork" button in the upper right corner.

2. **Clone the repository**

```bash
git clone https://github.com/YOUR_USERNAME/redis-proxy.git
cd redis-proxy
```

3. **Add the upstream repository**

```bash
git remote add upstream https://github.com/ORIGINAL_OWNER/redis-proxy.git
```

4. **Install dependencies**

```bash
go mod download
```

5. **Configure the environment**

```bash
cp .env.example .env
# Edit the .env file to configure Redis connection information
```

6. **Run the project**

```bash
go run main.go
```

7. **Test the connection**

```bash
redis-cli -p 16379
127.0.0.1:16379> PING
PONG
```

---

## Coding Standards

### Go Code Style

Follow [Effective Go](https://golang.org/doc/effective_go.html) and [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).

#### Naming Conventions

```go
// Package name: lowercase, single word
package proxy

// Exported type: uppercase first letter, camel case
type Server struct {}

// Unexported type: lowercase first letter, camel case
type redisCache struct {}

// Exported function: uppercase first letter, camel case
func NewServer() *Server {}

// Unexported function: lowercase first letter, camel case
func handleConnection() {}

// Constant: uppercase first letter, camel case
const MaxConnections = 1000

// Variable: camel case
var globalCache Cache
```

#### Commenting Conventions

```go
// Server represents the Redis proxy server
// It is responsible for accepting client connections and forwarding requests to Redis
type Server struct {
    listener net.Listener
}

// NewServer creates a new server instance
// listenAddr is the listening address in "host:port" format
// Returns a Server instance and a possible error
func NewServer(listenAddr string) (*Server, error) {
    // Implementation...
}
```

#### Error Handling

```go
// ✅ Good practice
result, err := doSomething()
if err != nil {
    return nil, fmt.Errorf("failed to do something: %w", err)
}

// ❌ Bad practice
result, _ := doSomething()  // Ignore error
```

#### Code Organization

```go
package proxy

import (
    // Standard library
    "context"
    "fmt"
    "net"
    
    // Third-party libraries
    "github.com/redis/go-redis/v9"
    
    // Internal project packages
    "redis-proxy/cache"
    "redis-proxy/config"
)

// Constants
const (
    DefaultPort = 16379
)

// Type definitions
type Server struct {
    // ...
}

// Constructor
func NewServer() *Server {
    // ...
}

// Methods
func (s *Server) Start() error {
    // ...
}

// Helper functions
func parseCommand() {}
```

### Formatting

Use `gofmt` or `goimports` to format the code:

```bash
# Format all files
gofmt -w .

# Or use goimports (automatically adds/removes imports)
goimports -w .
```

### Code Linting

Use `golint` and `go vet` to check the code:

```bash
# Install tools
go install golang.org/x/lint/golint@latest

# Run checks
golint ./...
go vet ./...
```

### Unit Tests

Write unit tests, and test coverage should be above 80%:

```go
// proxy/redis_test.go
package proxy

import (
    "testing"
)

func TestNewServer(t *testing.T) {
    server, err := NewServer(":16379")
    if err != nil {
        t.Fatalf("NewServer failed: %v", err)
    }
    if server == nil {
        t.Fatal("Expected non-nil server")
    }
}

func TestHandleCommand(t *testing.T) {
    tests := []struct {
        name    string
        cmd     []string
        wantErr bool
    }{
        {
            name:    "PING command",
            cmd:     []string{"PING"},
            wantErr: false,
        },
        {
            name:    "Empty command",
            cmd:     []string{},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test logic
        })
    }
}
```

Run tests:

```bash
# Run all tests
go test ./...

# Run tests and show coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

---

## Commit Guidelines

### Commit Message Format

Use the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <subject>

<body>

<footer>
```

#### Type

- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation only changes
- `style`: Changes that do not affect the meaning of the code (white-space, formatting, missing semi-colons, etc)
- `refactor`: A code change that neither fixes a bug nor adds a feature
- `perf`: A code change that improves performance
- `test`: Adding missing tests or correcting existing tests
- `chore`: Changes to the build process or auxiliary tools and libraries such as documentation generation

#### Scope

- `proxy`: Proxy server
- `cache`: Cache layer
- `config`: Configuration management
- `docs`: Documentation
- `deps`: Dependency updates

#### Examples

```bash
# New feature
git commit -m "feat(proxy): add support for MGET command"

# Bug fix
git commit -m "fix(cache): fix connection pool leak"

# Documentation update
git commit -m "docs: update installation guide"

# Refactor
git commit -m "refactor(proxy): simplify command parsing logic"

# Performance optimization
git commit -m "perf(cache): optimize connection pool size"
```

### Commit Best Practices

1. **Atomic commits**: Each commit should do one thing
2. **Clear messages**: Describe what and why
3. **Small and frequent**: Avoid large commits
4. **Tests pass**: Ensure tests pass before committing

---

## Pull Request Process

### 1. Create a branch

```bash
# Update the main branch
git checkout main
git pull upstream main

# Create a new branch
git checkout -b feature/your-feature-name
```

### 2. Develop and test

```bash
# Write code
# ...

# Run tests
go test ./...

# Run code checks
golint ./...
go vet ./...

# Format code
gofmt -w .
```

### 3. Commit changes

```bash
git add .
git commit -m "feat(proxy): add your feature"
```

### 4. Push to Fork

```bash
git push origin feature/your-feature-name
```

### 5. Create a Pull Request

1. Visit your Fork page
2. Click "New Pull Request"
3. Select your branch
4. Fill in the PR description

### PR Description Template

```markdown
## Description
Briefly describe what this PR does.

## Change Type
- [ ] Bug fix
- [ ] New feature
- [ ] Refactor
- [ ] Documentation update
- [ ] Performance optimization

## Related Issue
Closes #123

## Testing
Describe how you tested these changes.

## Checklist
- [ ] The code follows the project's standards
- [ ] Tests have been added/updated
- [ ] All tests pass
- [ ] The documentation has been updated
- [ ] The commit message follows the guidelines
```

### 6. Code Review

- Respond to review comments
- Make necessary changes
- Push updates

```bash
git add .
git commit -m "fix: address review comments"
git push origin feature/your-feature-name
```

### 7. Merge

After the PR is approved, a maintainer will merge your code.

---

## Issue Reporting

### Reporting a Bug

Use the Issue template to report a bug:

```markdown
## Bug Description
A clear and concise description of what the bug is.

## Steps to Reproduce
1. Go to '...'
2. Click on '....'
3. See error

## Expected Behavior
A clear and concise description of what you expected to happen.

## Actual Behavior
A clear and concise description of what actually happened.

## Environment Information
- OS: [e.g. macOS 12.0]
- Go Version: [e.g. 1.23.5]
- Redis Version: [e.g. 7.0]
- Redis Proxy Version: [e.g. 1.0.0]

## Logs
Paste relevant log output.

## Screenshots
If applicable, add screenshots to help explain your problem.

## Additional Context
Add any other context about the problem here.
```

### Pre-report Checklist

- [ ] Search existing issues to avoid duplicates
- [ ] Use the latest version
- [ ] Provide complete reproduction steps
- [ ] Include relevant logs and error messages

---

## Feature Requests

### Proposing a New Feature

Use the Issue template to propose a feature request:

```markdown
## Feature Description
A clear and concise description of the feature you want.

## Use Case
Describe the use case for this feature.

## Expected Behavior
Describe how you expect this feature to work.

## Alternatives
Describe any alternative solutions or features you've considered.

## Additional Context
Add any other context or screenshots about the feature request here.
```

### Feature Request Guidelines

1. **Clear description**: Explain the purpose and value of the feature
2. **Use case**: Provide specific use cases
3. **Feasibility**: Consider the feasibility of implementation
4. **Backward compatibility**: Consider the impact on existing features

---

## Development Tools

### Recommended VS Code Extensions

- Go (golang.go)
- Go Test Explorer (ethan-reesor.vscode-go-test-adapter)
- GitLens (eamodio.gitlens)
- Docker (ms-azuretools.vscode-docker)

### VS Code Configuration

`.vscode/settings.json`:

```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "package",
  "go.formatTool": "goimports",
  "editor.formatOnSave": true,
  "go.testFlags": ["-v"],
  "go.coverOnSave": true
}
```

---

## Release Process

### Versioning Specification

Follow [Semantic Versioning](https://semver.org/):

- **MAJOR** version when you make incompatible API changes
- **MINOR** version when you add functionality in a backwards-compatible manner
- **PATCH** version when you make backwards-compatible bug fixes

Example: `v1.2.3`

### Release Checklist

- [ ] All tests pass
- [ ] Update CHANGELOG.md
- [ ] Update version number
- [ ] Create Git tag
- [ ] Build Docker image
- [ ] Publish GitHub Release

---

## Community

### Get Help

- Submit an issue
- Check the documentation
- Participate in discussions

### Stay in Touch

- GitHub: [Project Address]
- Email: [Contact Email]

---

## License

By contributing, you agree that your contributions will be licensed under its MIT License.

---

## Acknowledgements

Thanks to all the people who contribute!

---

**Thank you again for your contribution!** 🎉
