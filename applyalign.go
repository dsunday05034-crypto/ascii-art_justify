package main

import "strings"

func applyAlign(line string, align string, width int) string {
	lineLen := len(line)

	if lineLen >= width {
		return line
	}

	// calculate the number of spaces needed to shift the line.
	space := width - lineLen

	switch align {
	case "right":
		return strings.Repeat(" ", space) + line
	case "center":
		left := space / 2
		return strings.Repeat(" ", left) + line
	default:
		return line
	}
}
