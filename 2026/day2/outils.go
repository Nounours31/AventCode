package day2

import "strings"

// Entry represents one key-value pair from an integer map.
type Entry struct {
	Key   int
	Value int
}

const (
	pattern    = "roygbv"
	lenPattern = len(pattern)
)

func Avance(chemin []byte) (int, bool) {
	tailleChemin := 0
	newPattern := pattern + pattern
	for _, b := range chemin {
		idx := -1
		if idx = strings.IndexByte(newPattern[1:], b); idx != -1 {
			tailleChemin += idx + 1
		} else {
			return 0, false
		}

		newPattern = newPattern[idx+1:]
		if len(newPattern) < 2*lenPattern {
			newPattern += pattern
		}
	}
	return tailleChemin, false
}

func Avance2(chemin []byte) (int, bool) {
	lettres := make(map[byte]int)
	for _, b := range chemin {
		lettres[b]++
	}

	tailleChemin := 0
	newPattern := pattern + pattern

	isFini := false
	for !isFini {
		// recherche de la meilleure lettre
		meilleureLettre := byte(0)
		meilleureDistance := -1
		for l, nb := range lettres {
			if nb == 0 {
				continue
			}

			idx := -1
			if idx = strings.IndexByte(newPattern[1:], l); idx != -1 {
				if idx+1 > meilleureDistance {
					meilleureDistance = idx + 1
					meilleureLettre = l
				}
			} else {
				continue
			}
		}

		if meilleureDistance >= 0 {
			idx := -1
			if idx = strings.IndexByte(newPattern[1:], meilleureLettre); idx != -1 {
				tailleChemin += idx + 1
			}

			newPattern = newPattern[idx+1:]
			if len(newPattern) < 2*lenPattern {
				newPattern += pattern
			}

			lettres[meilleureLettre]--

		} else {
			isFini = true
		}
	}
	return tailleChemin, false
}
