package main

import (
	"fmt"
	"os"
)

func main() {

	// sort out edge cases

	if len(os.Args) < 3 || os.Args[1] == "" {
		return 
	}
	if os.Args[1] == "\\n" {
		fmt.Println()
		return
	}

	// take user input

}

