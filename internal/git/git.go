package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Thfirmin/git-tool/platform"
)

// Git represents a git command executor
type Git struct {
	workDir string
}

// New creates a new Git instance
func New(workDir string) *Git {
	if workDir == "" {
		workDir, _ = os.Getwd()
	}
	return &Git{workDir: workDir}
}

// Execute runs a git command with the given arguments
func (g *Git) Execute(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.workDir
	
	// Set up proper stdout/stderr handling
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	// For Windows, ensure proper encoding
	if platform.IsWindows() {
		cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
	}
	
	err := cmd.Run()
	if err != nil {
		// Return stderr if available
		if stderr.Len() > 0 {
			return "", fmt.Errorf("%s", stderr.String())
		}
		return "", err
	}
	
	return strings.TrimSpace(stdout.String()), nil
}

// ExecuteInteractive runs a git command with direct stdout/stderr/stdin
func (g *Git) ExecuteInteractive(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.workDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	
	// For Windows, ensure proper encoding
	if platform.IsWindows() {
		cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
	}
	
	return cmd.Run()
}

// IsRepo checks if the current directory is a git repository
func (g *Git) IsRepo() bool {
	_, err := g.Execute("rev-parse", "--git-dir")
	return err == nil
}

// CurrentBranch returns the name of the current branch
func (g *Git) CurrentBranch() (string, error) {
	return g.Execute("rev-parse", "--abbrev-ref", "HEAD")
}

// Status returns the git status
func (g *Git) Status() (string, error) {
	return g.Execute("status", "--short")
}
