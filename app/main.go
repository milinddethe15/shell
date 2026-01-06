package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	for true {
		fmt.Print("$ ")
		command, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		command = strings.TrimSpace(command)
		if len(command) == 0 {
			continue
		}
		if command == "exit" {
			os.Exit(0)
		} else if command[:len("echo")] == "echo" {
			if len(command) > len("echo") {
				fmt.Println(command[len("echo "):])
			}
		} else if command[:len("type")] == "type" {
			if len(command) > len("type") {
				builtins := map[string]bool{
					"echo": true,
					"exit": true,
					"type": true,
				}
				typeCommand := command[len("type "):]
				if builtins[typeCommand] {
					fmt.Println(typeCommand + " is a shell builtin")
				} else if execPath, err := exec.LookPath(typeCommand); err == nil {
					fmt.Println(typeCommand + " is " + execPath)
				} else if execPath, err := exec.LookPath(typeCommand); err == nil {
					fmt.Println(typeCommand + " is " + execPath)
				} else {
					fmt.Println(typeCommand + ": not found")
				}
			}
		} else {
			fmt.Println(command + ": command not found")
		}
	}
}
