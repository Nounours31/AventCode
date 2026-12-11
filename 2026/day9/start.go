package day9

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day6 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var g *Grille = nil
	var err error = nil

	g, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	fmt.Printf("%s\n", g)
	fmt.Printf("%s\n", g.StringSimplifie())

	res := Propagate(g)
	fmt.Printf("%s\n", g.StringSimplifie())
	fmt.Printf("%d\n", res)

}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var g *Grille = nil
	var err error = nil

	g, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	fmt.Printf("%s\n", g)
	fmt.Printf("%s\n", g.StringSimplifie())

	res := Propagate2(g)
	fmt.Printf("%s\n", g.StringSimplifie())
	fmt.Printf("%d\n", res)
}
