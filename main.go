package main

import (
	"fmt"
	"os"
)

func main() {
	text := os.Args[1]

	banner, err := os.ReadFile("standard.txt")
	if err != nil {
		panic(err)
	}
	letters := [][]string{}
	char := []string(nil)
	count := 1

	start := 1
	for i := 1; i < len(banner); i++ {
		if banner[i] == '\n' {
			count++
			char = append(char, string(banner[start:i]))
			start = i + 1
		}

		if count == 9 {
			letters = append(letters, char)
			char = []string(nil)
			count = 0
		}
	}

	for i := range 8 {
		for _, v := range text {
			fmt.Print(letters[int(v)-32][i])
		}

		fmt.Println()
	}
}

