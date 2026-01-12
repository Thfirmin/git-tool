package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:     "st",
	Aliases: []string{"status"},
	Short:   "Show the working tree status",
	Long:    "Display the status of the working tree (shortcut for 'git status')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		return g.ExecuteInteractive("status")
	},
}
