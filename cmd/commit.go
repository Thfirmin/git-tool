package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	commitMessage string
	commitAmend   bool
	commitAll     bool
)

var commitCmd = &cobra.Command{
	Use:     "cm",
	Aliases: []string{"commit"},
	Short:   "Record changes to the repository",
	Long:    "Record changes to the repository (shortcut for 'git commit')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"commit"}
		
		if commitAll {
			gitArgs = append(gitArgs, "-a")
		}
		
		if commitAmend {
			gitArgs = append(gitArgs, "--amend")
		}
		
		if commitMessage != "" {
			gitArgs = append(gitArgs, "-m", commitMessage)
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	commitCmd.Flags().StringVarP(&commitMessage, "message", "m", "", "Commit message")
	commitCmd.Flags().BoolVar(&commitAmend, "amend", false, "Amend previous commit")
	commitCmd.Flags().BoolVarP(&commitAll, "all", "a", false, "Commit all changed files")
}
