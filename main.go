package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Wrlld1/assignment1/bank"
	"github.com/Wrlld1/assignment1/company"
	"github.com/Wrlld1/assignment1/library"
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
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		if choice == "1" {
			library.Run(scanner)
		} else if choice == "2" {
			shapes.Run()
		} else if choice == "3" {
			company.Run()
		} else if choice == "4" {
			bank.Run(scanner)
		} else if choice == "0" {
			fmt.Println("Bye!")
			return
		} else {
			fmt.Println("Wrong choice")
		}
	}
}
