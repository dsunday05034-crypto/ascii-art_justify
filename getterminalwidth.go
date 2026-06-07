package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const defaultWidth = 80

// getTerminalWidth returns the width of the terminal. If it cannot determine the width, it returns a default value.
func getTerminalWidth() int {
	// get the terminal size using the stty size command and link it standard input to stdout
	terminalSize := exec.Command("stty", "size")
	terminalSize.Stdin = os.Stdin

	output, err := terminalSize.Output()
	if err != nil {
		return defaultWidth
	}

	words := strings.Fields(string(output))
	if len(words) != 2 {
		return defaultWidth
	}

	width, err := strconv.Atoi(words[1])
	if err != nil {
		return defaultWidth
	}

	return width
}
