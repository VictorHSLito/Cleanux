package find

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	findCommand := &cobra.Command{
		Use:   "find",
		Short: "Find in main directories where the application could be installed",
		Long:  "This command will search the program name in all common directories like 'usr/bin', '/opt', '/etc/' and so on for some correspondece of the program name",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			programName := args[0]
			flag, err := cmd.Flags().GetBool("descritive")
			if err != nil {
				fmt.Print("An error ocurred while trying to execute this command with the flag\n")
				os.Exit(1)
			}
			if len(args) > 0 {
				executeSearch(programName, flag)
			}
		},
	}

	findCommand.Flags().BoolP("descritive", "d", false, "Print explaination of directories")
	return findCommand
}

func executeSearch(programName string, descritive bool) {
	commonFolders := map[string]string{
		"/etc":           "directory for configuration of programns",
		"/usr/bin":       "directory that holds user binaries folder",
		"/usr/local/bin": "directory that holds locally compiled binaries",
		"/opt":           "directory designed to store third-party software packages",
		"/usr/share":     "directory that holds shared data",
		"var/log":        "directory used to log",
	}

	found := false

	for dir, desc := range commonFolders {
		targetPath := filepath.Join(dir, programName)
		if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
			if descritive {
				rootDir := strings.Split(targetPath, "/")[1]
				fmt.Printf("Found '%s' in '%s': Usually '%s' is a %s\n", programName, targetPath, rootDir, desc)
			} else {
				fmt.Printf("Found '%s' in '%s'\n", programName, targetPath)
			}

			found = true
		}
	}

	if !found {
		fmt.Println("Program not found in common directories")
	}
}
