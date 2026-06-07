package main

import "fmt"

const (
	charHeight = 8
	separator  = 1
	topOffset  = 1
	startASCII = 32
)

// getCharacterRow extracts a single horizontal row slice for a specific character from the banner template
func getCharacterRow(ch rune, row int, bannerLines []string) (string, error) {
	if ch < 32 || ch > 126 {
		ch = 32 // Fallback non-printable characters to a standard space
	}

	index := int(ch) - startASCII
	startLine := topOffset + index*(charHeight+separator)
	lineIndex := startLine + row

	if lineIndex < 0 || lineIndex >= len(bannerLines) {
		return "", fmt.Errorf("invalid line index: %d", lineIndex)
	}

	return bannerLines[lineIndex], nil
}
