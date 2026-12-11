package day7

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day7 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var cheminComplet []*Chemin = nil
	var err error = nil

	cheminComplet, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res2 := EvaluateChemin(cheminComplet)
	fmt.Printf("%s\n", res2)

}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var cheminComplet []*Chemin = nil
	var err error = nil

	cheminComplet, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res2 := EvaluateChemin2(cheminComplet)
	fmt.Printf("%s\n", res2)
}
