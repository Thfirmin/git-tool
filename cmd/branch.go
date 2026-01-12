package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	branchDelete bool
	branchAll    bool
)

var branchCmd = &cobra.Command{
	Use:     "br",
	Aliases: []string{"branch"},
	Short:   "List, create, or delete branches",
	Long:    "Manage branches (shortcut for 'git branch')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"branch"}
		
		if branchDelete {
			gitArgs = append(gitArgs, "-d")
		}
		
		if branchAll {
			gitArgs = append(gitArgs, "-a")
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	branchCmd.Flags().BoolVarP(&branchDelete, "delete", "d", false, "Delete branch")
	branchCmd.Flags().BoolVarP(&branchAll, "all", "a", false, "List all branches")
}
