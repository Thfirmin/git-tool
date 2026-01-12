# git-tool (gt)

A very simple git CLI toolkit to make most used commands shorter and faster while keeping some interactive features.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- **Cross-platform support**: Works on Linux, macOS, Windows, and MSYS2
- **Shorter commands**: Use abbreviated commands like `st` instead of `status`
- **Interactive**: Maintains git's interactive features
- **Fast**: Written in Go for optimal performance
- **Single binary**: No dependencies required

## Installation

### From Source

Make sure you have Go 1.20 or later installed.

```bash
# Clone the repository
git clone https://github.com/Thfirmin/git-tool.git
cd git-tool

# Build the binary
make build

# Install to $GOPATH/bin (optional)
make install
```

### Pre-built Binaries

Download the latest release for your platform from the [releases page](https://github.com/Thfirmin/git-tool/releases).

#### Linux / macOS
```bash
# Make it executable
chmod +x gt-*

# Move to your PATH
sudo mv gt-* /usr/local/bin/gt
```

#### Windows
Simply download the `.exe` file and add it to your PATH.

## Usage

Git Tool (gt) provides shorter aliases for common git commands:

### Available Commands

| Command | Alias | Description |
|---------|-------|-------------|
| `gt st` | `status` | Show the working tree status |
| `gt add [files]` | - | Add file contents to the index |
| `gt cm` | `commit` | Record changes to the repository |
| `gt push` | - | Update remote refs |
| `gt pull` | - | Fetch from and integrate with another repository |
| `gt br` | `branch` | List, create, or delete branches |
| `gt co <branch>` | `checkout` | Switch branches or restore files |
| `gt lg` | `log` | Show commit logs |
| `gt df` | `diff` | Show changes between commits |
| `gt platform` | - | Display platform information |

### Examples

```bash
# Check status
gt st

# Add all changes
gt add

# Add specific file
gt add myfile.txt

# Commit with message
gt cm -m "Your commit message"

# Commit all changes
gt cm -a -m "Commit all changes"

# Push to remote
gt push

# Pull from remote with rebase
gt pull -r

# Create new branch
gt co -b feature-branch

# List all branches
gt br -a

# Show commit log
gt lg --oneline --graph

# Show diff stats
gt df --stat

# Check platform info
gt platform
```

### Command Options

Each command supports various flags. Use `--help` to see available options:

```bash
gt <command> --help
```

## Building for Multiple Platforms

```bash
# Build for all supported platforms
make build-all

# Binaries will be created in the build/ directory
```

Supported platforms:
- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64, 386)

## Development

```bash
# Download dependencies
make deps

# Run tests
make test

# Clean build artifacts
make clean
```

## Platform Detection

Git Tool automatically detects your platform and adapts accordingly:

- **Linux**: Native support
- **macOS**: Native support
- **Windows**: Native Windows support with proper terminal handling
- **MSYS2**: Detected and handled separately from standard Windows

You can check your platform detection with:
```bash
gt platform
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Author

Thiago Firmino

## Acknowledgments

- Built with [Cobra](https://github.com/spf13/cobra) CLI framework
- Inspired by git's command structure
