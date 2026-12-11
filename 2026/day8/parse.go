package day8

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type infos struct {
	seed   string
	start  int
	length int
}

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) (*infos, error) {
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
	result := infos{}
	result.seed = strings.Trim((strings.Split(lines[0], ":"))[1], " ")
	result.start, _ = strconv.Atoi(strings.Trim((strings.Split(lines[1], ":"))[1], " "))
	result.length, _ = strconv.Atoi(strings.Trim((strings.Split(lines[2], ":"))[1], " "))

	return &result, nil
}
