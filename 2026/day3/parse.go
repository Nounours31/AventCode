package day3

import (
	"fmt"
	"os"
	"strings"
)

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) ([][]bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}
	defer file.Close()
	dat, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}

	// Split the file content by carriage returns
	lines := strings.Split(strings.TrimSpace(string(dat)), "\r\n")
	// Convert each line to a boolean slice
	result := make([][]bool, len(lines))
	for i, line := range lines {
		result[i] = make([]bool, len(line))
		for j, c := range line {
			result[i][j] = (c == '#')
		}
	}

	return result, nil
}
