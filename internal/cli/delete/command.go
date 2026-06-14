package delete

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	deleteCmd := &cobra.Command{
		Use:   "del",
		Short: "Search for directories that have program name and delete it",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			programName := args[0]

			fmt.Printf("Program Name: %s\n", programName)
			executeDeletion(programName)
		},
	}

	return deleteCmd
}

func executeDeletion(programName string) {
	homeDir, _ := os.UserHomeDir()

	dirs := []string{homeDir, "/usr/local/bin", "/opt", "/etc"}

	for _, dir := range dirs {
		ok, path := isProgramInCommonFolders(programName, dir)
		if ok {
			fmt.Print("Proceed deletion? ")

			var input string

			_, err := fmt.Scan(&input)
			if err != nil {
				log.Fatal(err)
			}

			if input == "s" {
				cmd := exec.Command("rm", "-rf", path)

				err := cmd.Run()
				if err != nil {
					log.Fatal(err)
				}

				fmt.Printf("Directory %s deleted...", path)
			}
		}
	}
}

func isProgramInCommonFolders(programName, dir string) (bool, string) {
	targetPath := filepath.Join(dir, programName)

	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		fmt.Printf("Found %s in %s\n", programName, targetPath)
		return true, targetPath
	}

	return false, ""
}
