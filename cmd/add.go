package cmd

import (
	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	addAll      bool
	addUpdate   bool
	addPatch    bool
)

var addCmd = &cobra.Command{
	Use:   "add [files...]",
	Short: "Add file contents to the index",
	Long:  "Add file contents to the staging area (shortcut for 'git add')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"add"}
		
		if addAll {
			gitArgs = append(gitArgs, "-A")
		} else if addUpdate {
			gitArgs = append(gitArgs, "-u")
		} else if addPatch {
			gitArgs = append(gitArgs, "-p")
		}
		
		gitArgs = append(gitArgs, args...)
		
		// If no args and no flags, add all
		if len(args) == 0 && !addAll && !addUpdate && !addPatch {
			gitArgs = append(gitArgs, ".")
		}
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	addCmd.Flags().BoolVarP(&addAll, "all", "A", false, "Add all changes")
	addCmd.Flags().BoolVarP(&addUpdate, "update", "u", false, "Add only updated files")
	addCmd.Flags().BoolVarP(&addPatch, "patch", "p", false, "Interactively add changes")
}
