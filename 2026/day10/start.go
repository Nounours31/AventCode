package day10

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day10 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var allNodes []string = nil
	var err error = nil

	allNodes, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}
	fmt.Printf("%v", allNodes)
}

func Solve2(inputFile string) {
}
