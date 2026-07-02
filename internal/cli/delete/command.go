package delete

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "del",
		Short: "Search for directories that have program name and delete it",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			executeDeletion(args[0])
		},
	}
}

func executeDeletion(programName string) {
	reader := bufio.NewReader(os.Stdin)

	for _, dir := range searchDirectories() {
		found, path := isProgramInCommonFolders(programName, dir)
		if !found {
			continue
		}

		if !confirm(reader, "Proceed deletion? ") {
			continue
		}

		err := os.RemoveAll(path)

		if err == nil {
			fmt.Printf("Directory %s deleted...\n", path)
			continue
		}

		if errors.Is(err, os.ErrPermission) {
			fmt.Print("Permission denied, proceed with sudo? ")

			if handleUserInput(reader) == "y" {
				if err := proceedWithSudo(path); err != nil {
					fmt.Printf("sudo deletion failed: %v\n", err)
				}
			}
		}
	}
}

func extractHomeDirectory() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("error while trying to read user home directory: %v", err)
	}

	return homeDir
}

func handleUserInput(reader *bufio.Reader) string {
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("error trying to read input: %v", err)
		}

		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "yes":
			return "y"
		case "no":
			return "n"
		case "y", "n":
			return input
		default:
			fmt.Println("Invalid input, please try again. Accepted: [y/n, yes/no]")
		}
	}
}

func proceedWithSudo(path string) error {
	cmd := exec.Command("sudo", "rm", "-rf", path)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func isProgramInCommonFolders(programName, dir string) (bool, string) {
	targetPath := filepath.Join(dir, programName)

	if _, err := os.Stat(targetPath); err == nil {
		fmt.Printf("Found %s in %s\n", programName, targetPath)
		return true, targetPath
	}

	return false, ""
}

func searchDirectories() []string {
	homeDir := extractHomeDirectory()

	return []string{
		homeDir,
		"/usr/local/bin",
		"/opt",
		"/etc",
		filepath.Join(homeDir, ".config"),
		filepath.Join(homeDir, ".local"),
	}
}

func confirm(reader *bufio.Reader, message string) bool {
	fmt.Print(message)
	return handleUserInput(reader) == "y"
}
