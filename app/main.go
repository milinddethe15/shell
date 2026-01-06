package main

import (
	"bufio"
	"fmt"
	"os"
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
				if builtins[command[len("type "):]] {
					fmt.Println(command[len("type "):] + " is a shell builtin")
				} else {
					fmt.Println(command[len("type "):] + ": not found")
				}
			}
		} else {
			fmt.Println(command + ": command not found")
		}
	}
}
