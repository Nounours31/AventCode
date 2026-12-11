package day9

import (
	"fmt"
	"os"
	"strings"
)

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) (*Grille, error) {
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
	result := make(Grille, 0)
	for _, line := range lines {
		result = append(result, ListeTuiles(line))
	}
	result.InitBord()
	result.InitContext()
	return &result, nil
}

func ListeTuiles(line string) []*Tuile {
	retour := make([]*Tuile, 0)
	for _, c := range line {
		t := TuileFromChar(c)
		retour = append(retour, t)
	}

	return retour
}
