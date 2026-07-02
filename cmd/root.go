package cmd

import (
	"fmt"
	"os"

	"github.com/VictorHSLito/cleanux/internal/cli/delete"
	"github.com/VictorHSLito/cleanux/internal/cli/find"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cleanux",
	Short: "Cleanux is a CLI tool to help you remove applications easily",
	Long:  "Cleanux is a CLI tool to search and remove applications installed from non official Linux Distributions Repositories, such as manually extracted tar.gz packages, third-party binaries, AppImages, and others softwares installed outside the system package manager.",
}

func init() {
	rootCmd.AddCommand(find.NewCommand())
	rootCmd.AddCommand(delete.NewCommand())
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "An error occurred while executing cleanux: %s\n", err)
		os.Exit(1)
	}
}
