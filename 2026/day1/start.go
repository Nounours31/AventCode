package day1

import "fmt"

func Solve0(inputFile string) {
	fmt.Printf("%s\n", "Day1 rien à faire")
}

func Solve1(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var infos map[int]int = nil
	var err error = nil

	infos, err = ParseFile(inputFile)
	if err != nil {
		panic(err)
	}

	res := SortByValue(infos)

	fmt.Printf("%d\n", res[0].Key*res[1].Key*res[2].Key)
}

func Solve2(inputFile string) {
	// Read the input file and process it
	// This is a placeholder for the actual implementation

	var infos map[int]int = nil
	var err error = nil

	infos, err = ParseFile(inputFile)
	if err != nil {
		panic(err)
	}

	res := SortByValue(infos)
	i := len(res) - 1

	fmt.Printf("%d\n", res[i].Key*res[i-1].Key*res[i-2].Key)
}
