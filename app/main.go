package main

import (
	"bufio"
	"fmt"
	"os"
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

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Fprint(os.Stdout, "$ ")
		scanner.Scan()

		line := scanner.Text()

		args := strings.Fields(line)
		command := args[0]

		switch command {
		case "exit":
			// default exit code
			code := 0

			if len(args) > 1 {
				var err error
				code, err = strconv.Atoi(args[1])
				if err != nil {
					fmt.Fprintf(os.Stdout, "exit: invalid argument: %s\n", args[1])
					continue
				}
			}

			os.Exit(code)
		case "echo":
			if len(args) > 1 {
				fmt.Println(strings.Join(args[1:], " "))
			} else {
				fmt.Println()
			}
		case "type":
			cmdToCheck := args[1]
			if _, ok := builtIn[cmdToCheck]; ok {
				fmt.Printf("%s is a shell builtin\n", cmdToCheck)
			} else {
				fmt.Fprintf(os.Stdout, "%s: not found\n", cmdToCheck)
			}
		default:
			fmt.Fprintf(os.Stdout, "%s: command not found\n", line)
		}
	}
}
