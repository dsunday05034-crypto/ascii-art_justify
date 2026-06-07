package main

import (
	"bufio"
	"os"
	"strings"
)

func readFile(banner string) (string, error) {
	file, err := os.Open(banner)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var result []string

	for scanner.Scan() {
		result = append(result, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.Join(result, "\n"), nil
}
