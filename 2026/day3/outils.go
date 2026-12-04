package day3

// Entry represents one key-value pair from an integer map.
type Entry struct {
	Key   int
	Value int
}

const (
	pattern    = "roygbv"
	lenPattern = len(pattern)
)

func ChercheCarre(arbres [][]bool) int {
	// ----->j
	// |
	// V i
	nbCarres := 0
	for i := 0; i < len(arbres); i++ {
		for j := 0; j < len(arbres[i]); j++ {
			for k := 1; k < min(len(arbres[i])-j, len(arbres)-i); k++ {
				if arbres[i][j] && arbres[i+k][j] && arbres[i][j+k] && arbres[i+k][j+k] {
					nbCarres++
				}
			}
		}
	}
	return nbCarres
}

func ChercheCarre2(arbres [][]bool) int {
	// ----->j
	// |
	// V i
	nbCarres := 0
	for i := 0; i < len(arbres); i++ {
		for j := 0; j < len(arbres[i]); j++ {
			for offsetI := 0; offsetI < len(arbres); offsetI++ {
				for offsetJ := 1; offsetJ < len(arbres[i]); offsetJ++ {
					isValid := i+offsetI+offsetJ < len(arbres)
					isValid = isValid && j+offsetJ < len(arbres[i])
					isValid = isValid && j+offsetJ-offsetI >= 0
					isValid = isValid && j-offsetI < len(arbres[i]) && j-offsetI >= 0

					if isValid {
						if arbres[i][j] && arbres[i+offsetI][j+offsetJ] && arbres[i+offsetI+offsetJ][j+offsetJ-offsetI] && arbres[i+offsetJ][j-offsetI] {
							nbCarres++
						}
					}
				}
			}
		}
	}
	return nbCarres
}
