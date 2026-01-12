package cmd

import (
	"fmt"

	"github.com/Thfirmin/git-tool/internal/git"
	"github.com/spf13/cobra"
)

var (
	logOneline bool
	logGraph   bool
	logNum     int
)

var logCmd = &cobra.Command{
	Use:   "lg",
	Aliases: []string{"log"},
	Short: "Show commit logs",
	Long:  "Show commit history (shortcut for 'git log')",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkGitRepo(); err != nil {
			return err
		}
		
		g := git.New("")
		gitArgs := []string{"log"}
		
		if logOneline {
			gitArgs = append(gitArgs, "--oneline")
		}
		
		if logGraph {
			gitArgs = append(gitArgs, "--graph", "--decorate")
		}
		
		if logNum > 0 {
			gitArgs = append(gitArgs, "-n", fmt.Sprint(logNum))
		}
		
		gitArgs = append(gitArgs, args...)
		
		return g.ExecuteInteractive(gitArgs...)
	},
}

func init() {
	logCmd.Flags().BoolVar(&logOneline, "oneline", false, "Show one line per commit")
	logCmd.Flags().BoolVar(&logGraph, "graph", false, "Show commit graph")
	logCmd.Flags().IntVarP(&logNum, "num", "n", 0, "Limit number of commits")
}
