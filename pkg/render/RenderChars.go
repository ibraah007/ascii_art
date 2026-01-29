package render

import "fmt"

func RenderChars(text string, letters [][]string) {
	if text == "" {
		fmt.Println()
		return
	}
	for i := range 8 {
		for _, v := range text {
			fmt.Print(letters[int(v)-32][i])
		}

		fmt.Print("\n")
	}
}
