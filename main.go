package main

import (
	"fmt"
	"os"

	"github.com/Thfirmin/git-tool/cmd"
	"github.com/Thfirmin/git-tool/platform"
)

func main() {
	// Detect platform and display info
	info := platform.GetPlatformInfo()
	if os.Getenv("GT_DEBUG") != "" {
		fmt.Printf("Running on: %s\n", info)
	}

	// Execute command
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
