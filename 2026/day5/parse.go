package day5

import (
	"fmt"
	"os"
	"strings"
)

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) ([][]byte, error) {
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
	// Convert each line to a byte slice
	result := make([][]byte, len(lines))
	for i, line := range lines {
		result[i] = make([]byte, len(line))
		for j, c := range line {
			result[i][j] = byte(c)
		}
	}

	return result, nil
}
