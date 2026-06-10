package find

import (
	"fmt"
	"os/exec"
	"github.com/spf13/cobra"
)

var FindCommand = &cobra.Command{
		Use:   "find",
		Short: "Find in main folders where the application could be installed",
		Long:  "This command will search in all common folders like 'usr/bin', '/opt', '/etc/', some correspondece of the program name",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) > 0 {
				programName := args[0]
				executeSearch(programName)
			}
		},
}

func executeSearch(programName string) {
	path, err := exec.LookPath(programName)

	if err != nil {
		fmt.Println("Program not found")
	} else {
		fmt.Printf("Program %s found in: %s\n", programName, path)
	}
}
