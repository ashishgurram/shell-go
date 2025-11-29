package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
	"os/exec"
	"path/filepath"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Fprint(os.Stdout, "$ ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		switch {
		case input == "exit":
			exitCmd(input)
		case strings.HasPrefix(input, "echo"):
			echoCmd(input)
		case strings.HasPrefix(input, "type"):
			typeCmd(input)
		case strings.HasPrefix(input, "pwd"):
			pwdCmd(input)
		case strings.HasPrefix(input, "cd"):
			cdCmd(input)
		default:
			execCmd(input)
		}
	}
}

// splitPath splits PATH env variable into directories
// splitPath splits PATH env variable into directories
func splitPath(path string) []string {
	return strings.Split(path, ":")
}

// isExecutable checks if the file is executable by the user
func isExecutable(info os.FileInfo) bool {
	mode := info.Mode()
	return mode&0111 != 0
}

func cmdNotFound(cmd string) {
	fmt.Fprintf(os.Stderr, "%s: not found\n", cmd)
}

func exitCmd(cmd string) {
	parser := strings.SplitN(cmd, " ", 2)
	if len(parser) == 1 {
		os.Exit(0)
	}

	exitCode, err := strconv.ParseInt(parser[1], 10, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	os.Exit(int(exitCode))
}

func echoCmd(cmd string) {
	_, print, flag := strings.Cut(cmd, "echo")
	print = strings.TrimSpace(print)
	if flag {
		fmt.Println(print)
	}
}

func typeCmd(cmd string) {
	parser := strings.SplitN(cmd, " ", 2)
	introspectCmd := strings.TrimSpace(parser[1])

	switch introspectCmd {
	case "echo", "exit", "type", "pwd":
		fmt.Printf("%s is a shell builtin\n", introspectCmd)
	default:
		if path, ok := cmdinPath(introspectCmd); ok {
			fmt.Printf("%s is %s\n", introspectCmd, path)
		} else {
			cmdNotFound(introspectCmd)
		}
	}
}

func cmdinPath(cmd string) (string, bool) {
	env := os.Getenv("PATH")
	pathEnvVars := strings.Split(env, ":")

	for _, path := range pathEnvVars {
		fullPath := filepath.Join(path, cmd)
		info, err := os.Stat(fullPath)
		if err == nil && !info.IsDir() && isExecutable(info) {
			return fullPath, true
		}
	}
	return "", false

}

func execCmd(cmd string) {
	cmds := strings.Split(cmd, " ")
	execCmd := exec.Command(cmds[0], cmds[1:]...)

	execCmd.Stderr = os.Stderr
	execCmd.Stdin = os.Stdin
	execCmd.Stdout = os.Stdout

	err := execCmd.Run()
	if err != nil {
		cmdNotFound(cmds[0])
	}

}

func pwdCmd(_ string) {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid dir")
	}
	fmt.Println(dir)
}

func cdCmd(cmd string) {
	parser := strings.SplitN(cmd, " ", 2)
	introspectDir := strings.TrimSpace(parser[1])

	// Redirect to $HOME when dir is ~
	if introspectDir == "~" {
		introspectDir = os.Getenv("HOME")
	}

	err := os.Chdir(introspectDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: No such file or directory\n", introspectDir)
	}
}