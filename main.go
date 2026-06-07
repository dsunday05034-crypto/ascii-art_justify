package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	usageMsg := "usage: go run . [OPTION] [STRING] [BANNER]"

	if len(args) == 0 {
		fmt.Println(usageMsg)
		return
	}

	var input, banner, align = "", "banners/standard.txt", "left"

	// extract flag
	if strings.HasPrefix(args[0], "--align=") {
		align = strings.TrimPrefix(args[0], "--align=")
		if align != "left" && align != "right" && align != "center" && align != "justify" {
			fmt.Println(usageMsg)
			return
		}
		args = args[1:]
	}

	if len(args) == 0 {
		fmt.Println(usageMsg)
		return
	}

	switch len(args) {
	case 1:
		input = args[0]
	case 2:
		input = args[0]
		banner = "banners/" + strings.ToLower(args[1]) + ".txt"
	default:
		fmt.Println(usageMsg)
		return
	}

	width := getTerminalWidth()

	result, err := printASCII(banner, input, align, width)
	if err != nil {
		fmt.Printf("error processing banner file: %v\n", err)
		return
	}

	fmt.Print(result)
}
