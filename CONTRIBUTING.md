# Contributing to Git Tool

Thank you for your interest in contributing to Git Tool! This document provides guidelines and instructions for contributing.

## Development Setup

### Prerequisites

- Go 1.20 or later
- Git
- Make (optional but recommended)

### Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/git-tool.git
   cd git-tool
   ```

3. Install dependencies:
   ```bash
   make deps
   ```

4. Build the project:
   ```bash
   make build
   ```

## Project Structure

```
git-tool/
├── cmd/              # Command implementations
│   ├── root.go       # Root command and setup
│   ├── status.go     # Status command
│   ├── add.go        # Add command
│   └── ...           # Other commands
├── internal/
│   └── git/          # Git wrapper utilities
├── platform/         # Platform detection
├── main.go           # Application entry point
├── Makefile          # Build automation
└── README.md         # Documentation
```

## Making Changes

### Adding a New Command

1. Create a new file in `cmd/` directory (e.g., `cmd/yourcommand.go`)
2. Implement the command using the Cobra framework
3. Register it in `cmd/root.go` by adding it to the `init()` function
4. Add documentation for the command
5. Test your changes

Example:
```go
package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var yourCmd = &cobra.Command{
	Use:   "yourcmd",
	Short: "Short description",
	Long:  "Long description",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		g := git.New("")
		return g.ExecuteInteractive("your-git-command", args...)
	},
}
```

### Testing

Run tests before submitting:

```bash
make test
```

Add tests for new functionality:
- Place tests in the same package as the code
- Use the `_test.go` suffix for test files
- Follow existing test patterns

### Building

Test your changes on your platform:

```bash
make build
./gt yourcommand
```

For cross-platform testing:

```bash
make build-all
```

## Code Style

- Follow standard Go conventions
- Use `gofmt` to format your code
- Keep functions focused and concise
- Add comments for exported functions and types
- Use meaningful variable and function names

## Commit Messages

- Use clear and descriptive commit messages
- Start with a verb in present tense (e.g., "Add", "Fix", "Update")
- Keep the first line under 72 characters
- Add details in the body if needed

Example:
```
Add merge command with conflict detection

- Implement basic merge functionality
- Add flags for fast-forward and no-ff options
- Include interactive conflict resolution
```

## Pull Request Process

1. Update the README.md with details of changes if applicable
2. Ensure all tests pass
3. Update documentation for new features
4. Create a Pull Request with a clear description of changes
5. Reference any related issues

### PR Checklist

- [ ] Code builds without errors
- [ ] Tests pass
- [ ] New functionality includes tests
- [ ] Documentation is updated
- [ ] Commit messages are clear
- [ ] Code follows project style

## Platform Support

When adding features, ensure compatibility with:
- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64, 386)
- MSYS2

Use the `platform` package for platform-specific code:

```go
import "github.com/Thfirmin/git-tool/platform"

if platform.IsWindows() {
    // Windows-specific code
}

if platform.IsUnix() {
    // Unix-specific code
}
```

## Reporting Issues

When reporting issues, please include:
- Operating system and architecture
- Go version
- Git version
- Steps to reproduce
- Expected vs actual behavior
- Error messages or logs

## Questions?

Feel free to open an issue for:
- Bug reports
- Feature requests
- Documentation improvements
- Questions about the codebase

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

Thank you for contributing to Git Tool! 🎉
