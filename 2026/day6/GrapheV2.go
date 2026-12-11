package day6

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type GraphV2 struct {
	nodes       map[string]*NodeOfGraphV2
	sommet      *NodeOfGraphV2
	passageR0R1 *MatricePassage
}

func NewGraphV2() *GraphV2 {
	retour := GraphV2{
		nodes:       make(map[string]*NodeOfGraphV2),
		sommet:      nil,
		passageR0R1: nil,
	}
	return &retour
}

func (this *GraphV2) String() string {
	retour := fmt.Sprintf("Sommet %s\n", this.sommet)
	for i, x := range this.nodes {
		retour += fmt.Sprintf("%s) %s\n", i, x.String())
	}
	return retour
}

func (this *GraphV2) SortByNomAndPrint() {
	var a []*NodeOfGraphV2 = make([]*NodeOfGraphV2, len(this.nodes))
	i := 0
	for _, x := range this.nodes {
		a[i] = x
		i++
	}
	slices.SortFunc(a, func(u, v *NodeOfGraphV2) int {
		x, _ := strconv.Atoi(u.nom)
		y, _ := strconv.Atoi(v.nom)
		return cmp.Compare(x, y)
	})
	for _, x := range a {
		fmt.Printf("%s\n", x.String())
	}
}

func (this *GraphV2) AddNode(n *NodeOfGraphV2) *GraphV2 {
	if n != nil {
		(*this).nodes[n.nom] = n
	}
	return this
}

func (this *GraphV2) GetByName(n string) *NodeOfGraphV2 {
	if n != "" {
		return (*this).nodes[n]
	}
	return nil
}

func (this *GraphV2) GetByCoord(x, y int) *NodeOfGraphV2 {
	for _, v := range this.nodes {
		if v.IsMarque() {
			if v.x == x && v.y == y {
				return v
			}
		}
	}
	return nil
}
func (this *GraphV2) CommonChild(a, b *NodeOfGraphV2) *NodeOfGraphV2 {
	for _, v := range a.arc {
		for _, y := range b.arc {
			if y != nil && v != nil && *v == *y {
				return v
			}
		}
	}
	return nil
}

func (this *GraphV2) AddSommet(n *NodeOfGraphV2) *GraphV2 {
	if n != nil {
		this.AddNode(n)
		(*this).sommet = n
	}
	return this
}

func (this *GraphV2) Status() {
	nbNode := 0
	nbNodeMarque := 0
	for _, v := range this.nodes {
		nbNode++
		if v.IsMarque() {
			nbNodeMarque++
		}
	}
	fmt.Printf("%d/%d\n", nbNodeMarque, nbNode)
}

func (this *GraphV2) CommonChildNonMarque(a, b *NodeOfGraphV2) *NodeOfGraphV2 {
	if a == nil || b == nil {
		return nil
	}
	for _, v := range a.arc[:a.nbArc] {
		if !v.IsMarque() && slices.Contains(b.arc[:b.nbArc], v) {
			return v
		}
	}
	return nil
}

// OrienteCarte donne a chaque noeud de la grille ses coordonnees (x, y), la racine etant en (0, 0).
// Retourne (xMax, yMax), les coordonnees du coin oppose a la racine.
func (this *GraphV2) OrienteCarte() (int, int) {
	// racine : un coin de la grille, seuls les coins ont 2 arcs.
	// Le plus petit nom est retenu pour avoir la meme numerotation a chaque execution.
	var racine *NodeOfGraphV2 = nil
	for _, oneNode := range this.nodes {
		if oneNode.nbArc == 2 && (racine == nil || oneNode.nom < racine.nom) {
			racine = oneNode
		}
	}
	if racine == nil {
		panic("Pas de coin")
	}
	racine.Marque(0, 0)

	// premier arc : axe des abscisses, second arc : axe des ordonnees
	xMax := this.propageBord(racine.arc[0], 1, 0)
	yMax := this.propageBord(racine.arc[1], 0, 1)

	// noeuds internes : nouvelle racine (k, k) sur la diagonale,
	// puis progression le long des abscisses et le long des ordonnees
	for k := 1; k <= min(xMax, yMax); k++ {
		this.numeroteInterne(k, k)
		for i := k + 1; i <= xMax; i++ {
			this.numeroteInterne(i, k)
		}
		for j := k + 1; j <= yMax; j++ {
			this.numeroteInterne(k, j)
		}
	}
	return xMax, yMax
}

// propageBord marque un bord de la grille, de premier (voisin de la racine) jusqu'au coin suivant,
// en avancant de (dx, dy) a chaque noeud. Retourne la coordonnee du coin atteint.
func (this *GraphV2) propageBord(premier *NodeOfGraphV2, dx, dy int) int {
	noeudCourant := premier
	for i := 1; ; i++ {
		noeudCourant.Marque(i*dx, i*dy)

		// coin : fin du bord
		if noeudCourant.nbArc == 2 {
			return i
		}

		// 3 arcs : le precedent (marque), un noeud interne (4 arcs) et le suivant
		var suivant *NodeOfGraphV2 = nil
		for _, v := range noeudCourant.arc[:noeudCourant.nbArc] {
			if !v.IsMarque() && v.nbArc != 4 {
				suivant = v
			}
		}
		if suivant == nil {
			panic(fmt.Sprintf("Pas de suivant sur le bord apres %s", noeudCourant.nom))
		}
		noeudCourant = suivant
	}
}

// numeroteInterne marque le noeud (i, j).
// (i-1, j) et (i, j-1) ont deux voisins communs : (i-1, j-1), deja marque, et (i, j).
func (this *GraphV2) numeroteInterne(i, j int) {
	n := this.CommonChildNonMarque(this.GetByCoord(i-1, j), this.GetByCoord(i, j-1))
	if n == nil {
		panic(fmt.Sprintf("Pas de noeud pour (%d,%d)", i, j))
	}
	n.Marque(i, j)
}

// CalculeMatricePassage calcule la matrice de passage de R0 (repere donne par OrienteCarte) a R1,
// a partir de 3 noeuds non alignes dont les coordonnees dans R1 sont connues.
// La matrice depend de la numerotation R0 : elle est gardee pour GetCoordoneeDansR1.
func (this *GraphV2) CalculeMatricePassage(coordR1 map[string][2]int) MatricePassage {
	if len(coordR1) != 3 {
		panic("Il faut 3 noeuds de reference")
	}
	var p, q [3][2]int
	i := 0
	for nom, c := range coordR1 {
		n := this.GetByName(nom)
		if n == nil || !n.IsMarque() {
			panic(fmt.Sprintf("Noeud de reference %s absent ou sans coordonnees", nom))
		}
		p[i] = [2]int{n.x, n.y}
		q[i] = c
		i++
	}
	passage := NewMatricePassage(p, q)
	this.passageR0R1 = &passage
	return passage
}

// GetCoordoneeDansR1 donne les coordonnees dans R1 du noeud nom.
// OrienteCarte puis CalculeMatricePassage doivent avoir ete appeles avant.
func (this *GraphV2) GetCoordoneeDansR1(nom string) (int, int) {
	if this.passageR0R1 == nil {
		panic("Matrice de passage non calculee")
	}
	n := this.GetByName(nom)
	if n == nil || !n.IsMarque() {
		panic(fmt.Sprintf("Noeud %s absent ou sans coordonnees", nom))
	}
	return this.passageR0R1.Applique(n.x, n.y)
}
