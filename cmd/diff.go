package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	diffCached bool
	diffStat   bool
)

var diffCmd = &cobra.Command{
	Use:   "df [files...]",
	Aliases: []string{"diff"},
	Short: "Show changes between commits",
	Long:  "Show changes (shortcut for 'git diff')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"diff"}
		
		if diffCached {
			gitArgs = append(gitArgs, "--cached")
		}
		
		if diffStat {
			gitArgs = append(gitArgs, "--stat")
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	diffCmd.Flags().BoolVar(&diffCached, "cached", false, "Show staged changes")
	diffCmd.Flags().BoolVar(&diffStat, "stat", false, "Show diff stats")
}
