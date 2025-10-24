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
		default:
			fmt.Fprintf(os.Stdout, "%s: command not found\n", line)
		}
	}
}
