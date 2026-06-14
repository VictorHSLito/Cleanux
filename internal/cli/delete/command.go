package delete

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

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

// TODO: Refactor this function
// TODO: Add better handler input, right now it's not validing nothing
func executeDeletion(programName string) {
	homeDir, _ := os.UserHomeDir()

	dirs := []string{homeDir, "/usr/local/bin", "/opt", "/etc", filepath.Join(homeDir, ".config"), filepath.Join(homeDir, ".local")}

	for _, dir := range dirs {
		ok, path := isProgramInCommonFolders(programName, dir)
		if ok {
			fmt.Print("Proceed deletion? ")

			var input string

			_, err := fmt.Scan(&input)
			if err != nil {
				log.Fatal(err)
			}

			if input == "y" {
				cmd := exec.Command("rm", "-rf", path)

				err := cmd.Run()
				if err != nil {
					log.Fatal(err)
				}

				fmt.Printf("Directory %s deleted...\n", path)
			}
		}
	}
}

func isProgramInCommonFolders(programName, dir string) (bool, string) {
	targetPath := filepath.Join(dir, programName)

	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		fmt.Printf("Found %s in %s\n", programName, targetPath)
		fmt.Println("Verifying if your user have permission to deletion...")
		isUserHavePermission(targetPath)
		return true, targetPath
	}

	return false, ""
}

func isUserHavePermission(path string) bool {
	cmd := exec.Command("ls", "-l", path)

	var stdout bytes.Buffer

	cmd.Stdout = &stdout

	err := cmd.Run()
	if err != nil {
		log.Fatal(err)
	}

	permissions, _ := stdout.Peek(12)

	userPermissions := permissions[9:]

	return slices.Contains(userPermissions, 'w')
}
