package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	text := os.Args[1]

	if len(os.Args[1]) < 1 || os.Args[1] == "" {
		return
	}

	if os.Args[1] == "\\n" {
		fmt.Println()
		return
	} 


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

	textWithNewLine := strings.Split(text,"\\n")
	
	 if len(textWithNewLine) == 1 {
	 	RenderChars(textWithNewLine[0],letters)
	 } else {
		for _, v := range textWithNewLine{
			RenderChars(v,letters)
		}
	 }

	
}

func RenderChars(text string, letters [][]string) {
	for i := range 8 {
		for _, v := range text {
				fmt.Print(letters[int(v)-32][i])

		}

		fmt.Println()
	}
}
