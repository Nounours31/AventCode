package day9

// ------------------------------------------------
func Propagate(g *Grille) int {
	g.Propagate()
	return g.Prix()
}

func Propagate2(g *Grille) int {
	if g.Propagate2() {
		return g.Prix()
	}
	return -1
}
