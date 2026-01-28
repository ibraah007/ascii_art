package banner

import (
	"fmt"
	"os"
)

func LoadBanner(filename string) [][]string {
	data, _ := os.ReadFile(filename)

	letters := [][]string{}
	char := []string{}
	start := 0

	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			char = append(char, string(data[start:i]))
			start = i + 1

			if len(char) == 9 {
				letters = append(letters, char)
				char = []string{}
			}
		}
	}

	fmt.Println(len(letters))

	return letters
}
