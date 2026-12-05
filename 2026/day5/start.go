package day5

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day5 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var allLigneDeBouttons [][]Boutton = nil
	var err error = nil

	allLigneDeBouttons, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res := 0
	for _, ligneBoutton := range allLigneDeBouttons {
		res2 := EvaluateBouttons(ligneBoutton)
		res += res2
		fmt.Printf("%d / %d\n", res2, res)

	}
	fmt.Printf("%d\n", res)

}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var allLigneDeBouttons [][]Boutton = nil
	var err error = nil

	allLigneDeBouttons, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res := 0
	for _, ligneBoutton := range allLigneDeBouttons {
		res2 := EvaluateAllCheminsV2(ligneBoutton)
		res += res2
		fmt.Printf("%d / %d\n", res2, res)

	}
	fmt.Printf("%d\n", res)
}
