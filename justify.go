package main

import (
	"strings"
)

// justifyASCII builds a single row of graphic art while spacing the words out to the terminal margins
func justifyASCII(words []string, row int, bannerLines []string, width int) (string, error) {
	// check for single
	if len(words) <= 1 {
		var rowBuilder strings.Builder
		singleLine := strings.Join(words, " ")
		for _, ch := range singleLine {
			charRow, err := getCharacterRow(ch, row, bannerLines)
			if err != nil {
				return "", err
			}
			rowBuilder.WriteString(charRow)
		}
		return rowBuilder.String(), nil
	}

	// Calculate the ascii art width of all words combined (excluding spaces)
	wordsAsciiArt := make([]string, len(words))
	totalasciiWidth := 0

	for i, word := range words {
		var rowBuilder strings.Builder
		for _, ch := range word {
			charRow, err := getCharacterRow(ch, row, bannerLines)
			if err != nil {
				return "", err
			}
			rowBuilder.WriteString(charRow)
		}
		wordsAsciiArt[i] = rowBuilder.String()
		totalasciiWidth += len(wordsAsciiArt[i])
	}

	// calculations based on actual ascii art lengths
	gaps := len(words) - 1
	totalSpaces := width - totalasciiWidth

	if totalSpaces < 0 {
		return strings.Join(wordsAsciiArt, ""), nil
	}

	baseSpace := totalSpaces / gaps
	extra := totalSpaces % gaps

	var result strings.Builder

	// Assemble the justified ascii row
	for i, wordAscii := range wordsAsciiArt {
		result.WriteString(wordAscii)

		if i < gaps {
			spaces := baseSpace
			if extra > 0 {
				spaces++
				extra--
			}
			result.WriteString(strings.Repeat(" ", spaces))
		}
	}

	return result.String(), nil
}
