package platform

import (
	"os"
	"runtime"
	"strings"
)

// Platform represents the detected operating system
type Platform int

const (
	Linux Platform = iota
	MacOS
	Windows
	MSYS2
	Unknown
)

func (p Platform) String() string {
	switch p {
	case Linux:
		return "Linux"
	case MacOS:
		return "macOS"
	case Windows:
		return "Windows"
	case MSYS2:
		return "MSYS2"
	default:
		return "Unknown"
	}
}

// Detect returns the current platform
func Detect() Platform {
	switch runtime.GOOS {
	case "linux":
		return Linux
	case "darwin":
		return MacOS
	case "windows":
		// Check if running under MSYS2
		if isMSYS2() {
			return MSYS2
		}
		return Windows
	default:
		return Unknown
	}
}

// isMSYS2 checks if the program is running in MSYS2 environment
func isMSYS2() bool {
	// MSYS2 sets specific environment variables
	msystem := os.Getenv("MSYSTEM")
	if msystem != "" {
		return true
	}
	
	// Check for MSYS in PATH
	path := os.Getenv("PATH")
	if strings.Contains(strings.ToLower(path), "msys") {
		return true
	}
	
	return false
}

// GetPlatformInfo returns a formatted string with platform information
func GetPlatformInfo() string {
	p := Detect()
	return p.String() + " (" + runtime.GOOS + "/" + runtime.GOARCH + ")"
}

// IsWindows returns true if running on Windows or MSYS2
func IsWindows() bool {
	p := Detect()
	return p == Windows || p == MSYS2
}

// IsUnix returns true if running on Unix-like systems (Linux, macOS, MSYS2)
func IsUnix() bool {
	p := Detect()
	return p == Linux || p == MacOS || p == MSYS2
}
