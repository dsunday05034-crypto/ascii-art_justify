package main

import (
	"strings"
)

func printASCII(banner, input, align string, width int) (string, error) {
	content, err := readFile(banner)
	if err != nil {
		return "", err
	}

	bannerLines := strings.Split(content, "\n")

	input = strings.ReplaceAll(input, "\\n", "\n")
	inputLines := strings.Split(input, "\n")

	var result strings.Builder

	for _, line := range inputLines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		// If aligning by "justify", we calculate how spaces are split between input words
		var words []string
		if align == "justify" {
			words = strings.Fields(line)
		}

		// Build the ASCII art row by row
		for row := 0; row < charHeight; row++ {
			var rowBuilder string
			var err error

			if align == "justify" {
				// call justify function to build the ascii line with justified spacing
				rowBuilder, err = justifyASCII(words, row, bannerLines, width)
				if err != nil {
					return "", err
				}
			} else {
				// For left, right, and center: Build the line normally
				var normsAsciiArt strings.Builder
				for _, ch := range line {
					charRow, err := getCharacterRow(ch, row, bannerLines)
					if err != nil {
						return "", err
					}
					normsAsciiArt.WriteString(charRow)
				}
				// call applyAlign function to align the ascii line based on the specified alignment and terminal width
				rowBuilder = applyAlign(normsAsciiArt.String(), align, width)
			}

			result.WriteString(rowBuilder)
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}
