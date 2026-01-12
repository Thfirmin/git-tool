package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	checkoutNew bool
)

var checkoutCmd = &cobra.Command{
	Use:     "co",
	Aliases: []string{"checkout"},
	Short:   "Switch branches or restore files",
	Long:    "Switch branches or restore working tree files (shortcut for 'git checkout')",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"checkout"}
		
		if checkoutNew {
			gitArgs = append(gitArgs, "-b")
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	checkoutCmd.Flags().BoolVarP(&checkoutNew, "new", "b", false, "Create new branch")
}
