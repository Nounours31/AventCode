package day9

// ------------------------------------------------
func Propagate(g *Grille) int {
	g.Propagate()
	return g.Prix()
}
