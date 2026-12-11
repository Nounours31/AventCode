package day7

import (
	"fmt"
	"strconv"
)

func EvaluateChemin(chemin []*Chemin) *Coordonee {
	allLoc := CreateLocation(chemin)

	duTravail := !IsShovelEvaluated(allLoc)
	for duTravail {
		haschanged := Walk(chemin, allLoc)
		duTravail = !IsShovelEvaluated(allLoc)
		if duTravail && !haschanged {
			fmt.Printf("dead lock")
			panic("dead lock")
		}
	}
	fmt.Printf("%s\n", allLoc["SHOVEL"])
	fmt.Printf("%s\n", allLoc["X"])
	return allLoc["SHOVEL"]
}

func EvaluateChemin2(chemin []*Chemin) *Coordonee {
	allLoc := CreateLocation(chemin)

	duTravail := !IsShovelEvaluated(allLoc)
	for duTravail {
		haschanged := Walk2(chemin, allLoc)
		duTravail = !IsShovelEvaluated(allLoc)
		if duTravail && !haschanged {
			fmt.Printf("dead lock")
			panic("dead lock")
		}
	}
	fmt.Printf("%s\n", allLoc["SHOVEL"])
	fmt.Printf("%s\n", allLoc["X"])
	return allLoc["SHOVEL"]
}

func HasNonEvalueeCoord(allLoc map[string]*Coordonee) bool {
	for _, v := range allLoc {
		if !v.IsEvaluee() {
			return true
		}
	}
	return false
}

func IsShovelEvaluated(allLoc map[string]*Coordonee) bool {
	return allLoc["SHOVEL"].IsEvaluee() && allLoc["X"] != nil && allLoc["X"].IsEvaluee()
}

func Walk(chemin []*Chemin, allLoc map[string]*Coordonee) bool {
	haschanged := false

	for _, v := range chemin {
		if allLoc[v.Ope1].IsEvaluee() {
			continue
		}

		if v.o == From {
			if allLoc[v.Ope4].IsEvaluee() {
				x, _ := strconv.Atoi(v.Ope2)
				y, _ := strconv.Atoi(v.Ope3)
				c := NewCoordonee(x, y, true)
				allLoc[v.Ope1] = c.Add(allLoc[v.Ope4])
				haschanged = true
			}
		}

		if v.o == Between {
			if allLoc[v.Ope2].IsEvaluee() && allLoc[v.Ope3].IsEvaluee() {
				allLoc[v.Ope1] = allLoc[v.Ope2].Between(allLoc[v.Ope3])
				haschanged = true
			}
		}
	}
	return haschanged
}

// Walk2 fait comme Walk, mais exploite aussi chaque relation dans l'autre sens :
// une operande (Ope2, Ope3 ou Ope4) peut etre evaluee a partir de la cible Ope1.
func Walk2(chemin []*Chemin, allLoc map[string]*Coordonee) bool {
	haschanged := false

	for _, v := range chemin {
		cible := allLoc[v.Ope1]

		// From : Ope1 = Ope4 + decalage, donc Ope4 = Ope1 - decalage
		if v.o == From {
			x, _ := strconv.Atoi(v.Ope2)
			y, _ := strconv.Atoi(v.Ope3)
			decalage := NewCoordonee(x, y, true)
			reference := allLoc[v.Ope4]
			if !cible.IsEvaluee() && reference.IsEvaluee() {
				allLoc[v.Ope1] = reference.Add(decalage)
				haschanged = true
			} else if cible.IsEvaluee() && !reference.IsEvaluee() {
				allLoc[v.Ope4] = cible.Sub(decalage)
				haschanged = true
			}
		}

		// Between : Ope1 = (Ope2 + Ope3) / 2, donc Ope3 = 2*Ope1 - Ope2 et Ope2 = 2*Ope1 - Ope3
		if v.o == Between {
			borne1 := allLoc[v.Ope2]
			borne2 := allLoc[v.Ope3]
			if !cible.IsEvaluee() && borne1.IsEvaluee() && borne2.IsEvaluee() {
				allLoc[v.Ope1] = borne1.Between(borne2)
				haschanged = true
			} else if cible.IsEvaluee() && borne1.IsEvaluee() && !borne2.IsEvaluee() {
				allLoc[v.Ope3] = cible.Symetrique(borne1)
				haschanged = true
			} else if cible.IsEvaluee() && !borne1.IsEvaluee() && borne2.IsEvaluee() {
				allLoc[v.Ope2] = cible.Symetrique(borne2)
				haschanged = true
			}
		}
	}
	return haschanged
}

func CreateLocation(chemin []*Chemin) map[string]*Coordonee {
	retour := make(map[string]*Coordonee)
	for _, pas := range chemin {
		if pas.o == At {
			x, _ := strconv.Atoi(pas.Ope2)
			y, _ := strconv.Atoi(pas.Ope3)
			retour[pas.Ope1] = NewCoordonee(x, y, true)
		}
		if pas.o == From {
			if retour[pas.Ope1] == nil {
				retour[pas.Ope1] = NewCoordonee(0, 0, false)
			}
			if retour[pas.Ope4] == nil {
				retour[pas.Ope4] = NewCoordonee(0, 0, false)
			}
		}
		if pas.o == Between {
			if retour[pas.Ope1] == nil {
				retour[pas.Ope1] = NewCoordonee(0, 0, false)
			}
			if retour[pas.Ope2] == nil {
				retour[pas.Ope2] = NewCoordonee(0, 0, false)
			}
			if retour[pas.Ope3] == nil {
				retour[pas.Ope3] = NewCoordonee(0, 0, false)
			}
		}
	}
	return retour
}
