package day1

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) (map[int]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}
	defer file.Close()

	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)
	scanner.Split(splitLines)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		value := scanner.Text()
		if value == "" {
			continue
		}

		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("parse integer on line %d (%q): %w", lineNumber, value, err)
		}
		counts[number]++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input file: %w", err)
	}

	return counts, nil
}

func splitLines(data []byte, atEOF bool) (int, []byte, error) {
	for i, char := range data {
		if char != '\r' && char != '\n' {
			continue
		}
		if char == '\r' && i+1 == len(data) && !atEOF {
			return 0, nil, nil
		}

		advance := i + 1
		if char == '\r' && advance < len(data) && data[advance] == '\n' {
			advance++
		}
		return advance, data[:i], nil
	}

	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
