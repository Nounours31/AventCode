package day4

import (
	"fmt"
	"os"
	"strings"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day4 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var allCodeBarre [][]byte = nil
	var err error = nil

	allCodeBarre, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res := 0
	for _, ligne := range allCodeBarre {
		res2 := ChercheCodeBarre(ligne)
		res += res2
		fmt.Printf("%d - %s / %d\n", res2, ligne, res)

	}
	fmt.Printf("%d\n", res)

}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var allMemeCodeBarre [][]byte = nil
	var err error = nil

	allMemeCodeBarre, err = ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	allMemeCodeBarreAsString := make([]string, len(allMemeCodeBarre))
	for i, ligne := range allMemeCodeBarre {
		allMemeCodeBarreAsString[i] = string(ligne)
	}

	codeBarre := strings.Join(allMemeCodeBarreAsString, "")
	codeBarre = strings.ReplaceAll(codeBarre, " ", "")
	codeBarre = strings.ReplaceAll(codeBarre, "\t", "")
	codeBarreAsByte := []byte(codeBarre)
	res := ChercheCodeBarre(codeBarreAsByte)
	fmt.Printf("%d\n", res)
}
