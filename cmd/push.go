package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	pushForce bool
	pushTags  bool
)

var pushCmd = &cobra.Command{
	Use:   "push [remote] [branch]",
	Short: "Update remote refs",
	Long:  "Update remote repository (shortcut for 'git push')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"push"}
		
		if pushForce {
			gitArgs = append(gitArgs, "--force-with-lease")
		}
		
		if pushTags {
			gitArgs = append(gitArgs, "--tags")
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	pushCmd.Flags().BoolVarP(&pushForce, "force", "f", false, "Force push with lease")
	pushCmd.Flags().BoolVarP(&pushTags, "tags", "t", false, "Push tags")
}
