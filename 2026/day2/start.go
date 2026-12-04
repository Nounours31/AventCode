package day2

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day2 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var infos [][]byte = nil
	var err error = nil

	infos, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	for _, info := range infos {
		res, _ := Avance(info)
		fmt.Printf("%s - %d\n", string(info), res)
	}
}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var infos [][]byte = nil
	var err error = nil

	infos, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	for _, info := range infos {
		res, _ := Avance2(info)
		fmt.Printf("%s - %d\n", string(info), res)
	}
}
