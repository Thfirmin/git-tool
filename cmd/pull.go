package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	pullRebase bool
)

var pullCmd = &cobra.Command{
	Use:   "pull [remote] [branch]",
	Short: "Fetch from and integrate with another repository",
	Long:  "Fetch and merge changes (shortcut for 'git pull')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"pull"}
		
		if pullRebase {
			gitArgs = append(gitArgs, "--rebase")
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	pullCmd.Flags().BoolVarP(&pullRebase, "rebase", "r", false, "Rebase instead of merge")
}
