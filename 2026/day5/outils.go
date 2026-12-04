package day5

import "strings"

// Entry represents one key-value pair from an integer map.
type Entry struct {
	Key   int
	Value int
}

func ChercheCodeBarre(ligne []byte) int {
	frequence := 1
	frequenceMax := len(ligne) - 1

	for frequence <= frequenceMax {
		pattern := make([]byte, frequence)
		copy(pattern, ligne[:frequence])

		patternValid := true
		var i int = 0
		for ; patternValid; i += frequence {
			// ne pas deborder
			tailleMasque := min(len(ligne)-i, frequence)
			if (tailleMasque <= 0) || (i >= len(ligne)) {
				break
			}

			if MyCompare(string(ligne[i:i+tailleMasque]), string(pattern), tailleMasque) == 0 {
			} else {
				// -------------------------
				// Est ce que le pattern contient '?'
				// Si oui je peux essayer de le remplacer par la lettre correspondante
				// -------------------------
				if strings.Contains(string(pattern), "?") {
					// Je remplace dans pattern par la lettre correspondante et je reteste
					hasChanged := false
					for k := 0; (k < frequence) && (i+k < len(ligne)); k++ {
						if pattern[k] == '?' && ligne[i+k] != '?' {
							pattern[k] = ligne[i+k]
							hasChanged = true
						}
					}
					if !hasChanged {
						patternValid = false
					}
					// je reteste le pattern modifié
					i = 0
				} else {
					patternValid = false
				}
			}
		}
		if patternValid {
			return frequence
		} else {
			frequence++
		}
	}
	return frequence
}

func MyCompare(ligne, pattern string, tailleMasque int) int {
	for i := 0; i < tailleMasque; i++ {
		if ligne[i] == byte('?') {
			continue
		}
		if ligne[i] != pattern[i] {
			return 1
		}
	}
	return 0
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
