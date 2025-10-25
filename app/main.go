package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var (
	_ = fmt.Fprint
	_ = os.Stdout
)

func main() {
	// Define built-in commands

	builtIn := make(map[string]struct{})
	builtIn["exit"] = struct{}{}
	builtIn["echo"] = struct{}{}
	builtIn["type"] = struct{}{}
	builtIn["pwd"] = struct{}{}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Fprint(os.Stdout, "$ ")
		scanner.Scan()

		line := scanner.Text()

		parts := strings.Fields(line)
		command := parts[0]
		args := parts[1:]

		switch command {
		case "exit":
			// default exit code
			code := 0

			if len(args) > 1 {
				var err error
				code, err = strconv.Atoi(args[0])
				if err != nil {
					fmt.Fprintf(os.Stdout, "exit: invalid argument: %s\n", args[0])
					continue
				}
			}

			os.Exit(code)
		case "echo":
			if len(args) > 0 {
				fmt.Println(strings.Join(args, " "))
			} else {
				fmt.Println()
			}
		case "type":
			if len(args) < 1 {
				fmt.Println("type: missing argument")
				continue
			}

			cmdToCheck := args[0]

			// Step 1: Check if built-in
			if _, ok := builtIn[cmdToCheck]; ok {
				fmt.Printf("%s is a shell builtin\n", cmdToCheck)
				continue
			}

			// Step 2: Check PATH for executable
			found := false
			pathDirs := strings.Split(os.Getenv("PATH"), ":")
			for _, dir := range pathDirs {
				fullPath := filepath.Join(dir, cmdToCheck)
				info, err := os.Stat(fullPath)
				if err != nil {
					continue
				}
				// Check if file is executable
				if !info.IsDir() && info.Mode()&0o111 != 0 {
					fmt.Printf("%s is %s\n", cmdToCheck, fullPath)
					found = true
					break
				}
			}

			if !found {
				fmt.Printf("%s: not found\n", cmdToCheck)
			}
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(dir)
		case "cd":

			// No arguments -> go to home directory
			if len(args) == 0 {
				homeDir, err := os.UserHomeDir()
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error changing to home directory:", err)
					break
				}
				if err := os.Chdir(homeDir); err != nil {
					fmt.Fprintln(os.Stderr, "Error changing directory:", err)
				}
				break
			}

			// Expand ~ to home directory
			path := args[0]
			if strings.HasPrefix(path, "~") {
				homeDir, err := os.UserHomeDir()
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error changing to home directory:", err)
					break
				}

				path = strings.Replace(path, "~", homeDir, 1)
			}
			if err := os.Chdir(path); err != nil {
				fmt.Printf("%s: %s: No such file or directory\n", command, args[0])
				continue
			}
		default:
			path, err := exec.LookPath(command)
			if err != nil {
				fmt.Printf("%s: not found \n", command)
				continue
			}

			externalCmd := exec.Command(path)
			externalCmd.Args = append([]string{command}, args...)

			externalCmd.Stdin = os.Stdin
			externalCmd.Stdout = os.Stdout
			externalCmd.Stderr = os.Stderr

			if err := externalCmd.Run(); err != nil {
				fmt.Fprintln(os.Stderr, "Error executing program:", err)
			}
		}
	}
}
