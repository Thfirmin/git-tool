package cmd

import (
	"fmt"

	"github.com/Thfirmin/git-tool/platform"
	"github.com/spf13/cobra"
)

var platformCmd = &cobra.Command{
	Use:   "platform",
	Short: "Display platform information",
	Long:  "Display information about the current platform and system",
	Run: func(cmd *cobra.Command, args []string) {
		info := platform.GetPlatformInfo()
		p := platform.Detect()
		
		fmt.Printf("Platform: %s\n", p)
		fmt.Printf("Details: %s\n", info)
		fmt.Printf("Unix-like: %v\n", platform.IsUnix())
		fmt.Printf("Windows-based: %v\n", platform.IsWindows())
	},
}
