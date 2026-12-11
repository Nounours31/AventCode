package day8

import (
	"fmt"
	"os"
)

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day8 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	infos, err := ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	res := GenerePwd(infos)
	fmt.Printf("%s\n", res)

}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	infos, err := ParseFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		fmt.Printf("Current working directory: %s\n", func() any { d, _ := os.Getwd(); return d }())
		panic(err)
	}

	infos.start = infos.start + 100000000000000
	res := GenerePwd2(infos)
	fmt.Printf("%s\n", res)
}
