package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/mnrk-007/assignment1/bank"
	"github.com/mnrk-007/assignment1/company"
	"github.com/mnrk-007/assignment1/library"
	"github.com/mnrk-007/assignment1/shapes"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("Choose: ")
		if !in.Scan() {
			return
		}
		switch in.Text() {
		case "1":
			library.Run(in, os.Stdout)
		case "2":
			shapes.Run(os.Stdout)
		case "3":
			company.Run(os.Stdout)
		case "4":
			bank.Run(in, os.Stdout)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please enter 0–4.")
		}
	}
}
