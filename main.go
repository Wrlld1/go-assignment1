package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Wrlld1/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("=== Main menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		if choice == "1" {
			fmt.Println("Library")
		} else if choice == "2" {
			shapes.Run()
		} else if choice == "3" {
			fmt.Println("Company")
		} else if choice == "4" {
			fmt.Println("Bank")
		} else if choice == "0" {
			fmt.Println("Bye!")
			return
		} else {
			fmt.Println("Wrong choice")
		}
	}
}
