package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) == 0 {
		fmt.Println("No arguments provided")
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "login" {
		login()
	}
}

func login() {
	fmt.Println("test")
}
