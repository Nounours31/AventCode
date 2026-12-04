package day3

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day3 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var positionArbre [][]bool = nil
	var err error = nil

	positionArbre, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res := ChercheCarre(positionArbre)
	fmt.Printf("%d\n", res)

}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var positionArbre [][]bool = nil
	var err error = nil

	positionArbre, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res := ChercheCarre2(positionArbre)
	fmt.Printf("%d\n", res)
}
