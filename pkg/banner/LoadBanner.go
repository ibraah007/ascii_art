package banner

import (
	"os"
)

func LoadBanner(filename string) [][]string {
	data, _ := os.ReadFile(filename)

	letters := [][]string{}
	char := []string{}
	start := 1

	for i := 1; i < len(data); i++ {
		if data[i] == '\n' {
			char = append(char, string(data[start:i]))
			start = i + 1

			if len(char) == 9 {
				letters = append(letters, char)
				char = []string{}
			}
		}
	}
	letters = append(letters, char)

	return letters
}
