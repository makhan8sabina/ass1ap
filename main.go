package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/makhan8sabina/ass1ap.git/bank"
	"github.com/makhan8sabina/ass1ap.git/company"
	"github.com/makhan8sabina/ass1ap.git/library"
	"github.com/makhan8sabina/ass1ap.git/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("---Main menu---")
		fmt.Println("(1) Library, (2) Shapes, (3) Company, (4) Bank, (0) Exit")
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			return
		}
		switch strings.TrimSpace(line) {
		case "1":
			library.RunLibrary()
		case "2":
			shapes.RunShapes()
		case "3":
			company.RunCompany()
		case "4":
			bank.RunBank()
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
