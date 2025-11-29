package main

import (
	"bufio"
	"fmt"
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

		// Handle 'type' builtin
		if len(input) >= 5 && input[:5] == "type " {
			arg := input[5:]
			// Check for builtins
			if arg == "exit" || arg == "echo" {
				fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", arg)
				continue
			}
			// Search PATH for executable
			pathEnv := os.Getenv("PATH")
			found := false
			for _, dir := range splitPath(pathEnv) {
				fullPath := dir + string(os.PathSeparator) + arg
				info, err := os.Stat(fullPath)
				if err == nil && !info.IsDir() && isExecutable(info) {
					fmt.Fprintf(os.Stdout, "%s is %s\n", arg, fullPath)
					found = true
					break
				}
			}
			if !found {
				fmt.Fprintf(os.Stdout, "%s: not found\n", arg)
			}
			continue
		}

		fmt.Fprintf(os.Stdout, "%s: command not found\n", input)
	}

}

// splitPath splits PATH env variable into directories
func splitPath(path string) []string {
	var dirs []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == ':' {
			dirs = append(dirs, path[start:i])
			start = i + 1
		}
	}
	if start < len(path) {
		dirs = append(dirs, path[start:])
	}
	return dirs
}

// isExecutable checks if the file is executable by the user
func isExecutable(info os.FileInfo) bool {
	mode := info.Mode()
	return mode&0111 != 0
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}

		input = strings.TrimSpace(input)
		switch {
		case strings.HasPrefix(input, "exit"):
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
	case "echo", "exit", "type":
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
		if _, err := os.Stat(filepath.Join(path, cmd)); err == nil {
			return filepath.Join(path, cmd), true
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