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
		if command == "exit" {
			os.Exit(0)
		} else if command[:len("echo")] == "echo" {
			if len(command) > len("echo"){
				fmt.Println(command[len("echo "):])
			}
		} else {
			fmt.Println(command + ": command not found")
		}
	}
}
