package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	for {
		command := read_input()
		terminate := execute(command)
		if terminate {
			break
		}
	}
}

func read_input() string {
	fmt.Fprint(os.Stdout, "$ ")
	command, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		fmt.Println("IO Error")
	}
	return command
}

func execute(command string) bool {
	if command == "exit 0\n" {
		//fmt.Println("Exit with status 0 (success)")
		return true
	} else if command == "exit 1\n" {
		//fmt.Println("Exit with status 1 (failure)")
		return true
	} else {
		fmt.Println(command[:len(command)-1] + ": command not found")
		return false
	}
}

//while true:
//command = read_input()      # READ step
//result = execute(command)   # EVAL step
//display(result)
