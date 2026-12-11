package day6

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type node struct {
	value    int
	children []int
}

func (n *node) String() string {
	s := ""
	for i, childValue := range n.children {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%1d", childValue)
	}
	return fmt.Sprintf("%2d-%s", n.value, s)
}

func (n *node) addChild(childValue int) {
	n.children = append(n.children, childValue)
}

func FromString(s string) *node {
	s2 := strings.ReplaceAll(s, " ", "")
	parts := strings.Split(s2, "-")
	value, _ := strconv.Atoi(parts[0])

	node := &node{value: value}
	for _, subPart := range strings.Split(parts[1], ",") {
		if childValue, err := strconv.Atoi(subPart); err == nil {
			node.addChild(childValue)
		}
	}
	return node
}

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) ([]*node, error) {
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
	result := make([]*node, 0)
	for _, line := range lines {
		result = append(result, FromString(line))
	}

	for i, x := range result {
		fmt.Printf("%d) %s\n", i, x.String())
	}

	return result, nil
}
