package main

import (
	"fmt"
	"os"
)

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		var input string
		_, err := fmt.Fscanln(os.Stdin, &input)
		if err != nil {
			// If input is empty (e.g., user presses Enter), just continue
			continue
		}
		if input == "exit" {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stdout, "%s: command not found\n", input)
	}
}
