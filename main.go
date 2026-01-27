package main

import (
	"fmt"
	"os"
	"strings"

	lb "ascii-art/banner"
)

func main() {
	text := os.Args[1]

	if len(os.Args) < 2 || os.Args[1] == "" {
		return
	}

	if os.Args[1] == "\\n" {
		fmt.Println()
		return
	}

	var userOpt byte

	fmt.Println("Please choose a banner file from options below by enterring the corresponding number:\n[1]. Standard \n[2]. Shadow \n[3]. Thinkertoy")
	_, err := fmt.Scanf("%c", &userOpt)
	if err != nil {
		panic(err)
	}

	var letters [][]string

	if userOpt == '1' {
		fmt.Println("Loading Standard banners ...")
		letters = lb.LoadBanner("standard.txt")
	} else if userOpt == '2' {
		fmt.Println("Loading Shadow banners ...")
		letters = lb.LoadBanner("shadow.txt")
	} else if userOpt == '3' {
		fmt.Println("Loading Thinkertoy banners ...")
		letters = lb.LoadBanner("thinkertoy.txt")
	} else {
		fmt.Println("Enter a valid choice")
	}

	for _, line := range strings.Split(text, "\\n") {
		RenderChars(line, letters)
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
