package day6

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type Graph struct {
	nodes  map[string]*NodeOfGraph
	sommet *NodeOfGraph
}

func NewGraph() *Graph {
	retour := Graph{
		nodes:  make(map[string]*NodeOfGraph),
		sommet: nil,
	}
	return &retour
}

func (this *Graph) String() string {
	retour := fmt.Sprintf("Sommet %s\n", this.sommet)
	for i, x := range this.nodes {
		retour += fmt.Sprintf("%s) %s\n", i, x.String())
	}
	return retour
}

func (this *Graph) SortByProfAndPrint() {
	var a []*NodeOfGraph = make([]*NodeOfGraph, len(this.nodes))
	i := 0
	for _, x := range this.nodes {
		a[i] = x
		i++
	}
	slices.SortFunc(a, func(u, v *NodeOfGraph) int {
		return cmp.Compare(u.profondeur, v.profondeur)
	})
	for _, x := range a {
		fmt.Printf("%s\n", x.String())
	}
}

func (this *Graph) SortByNomAndPrint() {
	var a []*NodeOfGraph = make([]*NodeOfGraph, len(this.nodes))
	i := 0
	for _, x := range this.nodes {
		a[i] = x
		i++
	}
	slices.SortFunc(a, func(u, v *NodeOfGraph) int {
		x, _ := strconv.Atoi(u.nom)
		y, _ := strconv.Atoi(v.nom)
		return cmp.Compare(x, y)
	})
	for _, x := range a {
		fmt.Printf("%s\n", x.String())
	}
}

func (this *Graph) AddNode(n *NodeOfGraph) *Graph {
	if n != nil {
		(*this).nodes[n.nom] = n
	}
	return this
}

func (this *Graph) GetByName(n string) *NodeOfGraph {
	if n != "" {
		return (*this).nodes[n]
	}
	return nil
}

func (this *Graph) AddSommet(n *NodeOfGraph) *Graph {
	if n != nil {
		this.AddNode(n)
		(*this).sommet = n
	}
	return this
}

func (this *Graph) Status() {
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

func (this *Graph) ScanForProfondeur(n *NodeOfGraph) int {
	// trouver un sommet

	var root *NodeOfGraph = n
	if n == nil {
		for _, oneNode := range this.nodes {
			if oneNode.nbArc == 2 {
				root = oneNode
				break
			}
		}
	}

	if root == nil {
		panic("Pas de sommet")
	} else {
		return this._scanForProfondeur(root)
	}
}

func (this *Graph) _scanForProfondeur(root *NodeOfGraph) int {
	this.SortByNomAndPrint()

	ProfondeurMax := 1
	IDProfondeurMax := 0
	taille_cote := 0
	for _, oneNode := range this.nodes {
		if oneNode.nbArc == 2 {
			oneNode.Marque(1)
		}
		if oneNode.nbArc == 3 {
			oneNode.Marque(1)
			taille_cote++
		}
	}
	this.SortByProfAndPrint()

	taille_cote = 2 + taille_cote/4
	fmt.Printf("%d\n", taille_cote)

	this.Status()
	debug := false
	fin := false

	i := 1
	for !fin {
		i++
		fin = true
		for id, oneNode := range this.nodes {
			if debug {
				fmt.Printf("ID %s\n", id)
			}
			if oneNode.IsMarque() {
				continue
			} else {
				if oneNode.HasUnNoeudAdjacentDeProf(i - 1) {

					oneNode.Marque(i)
					if i > ProfondeurMax {
						IDProfondeurMax, _ = strconv.Atoi(id)
						ProfondeurMax = i
					}
				}
				fin = false
			}
		}
		this.Status()
		this.SortByProfAndPrint()
	}
	this.SortByProfAndPrint()
	return IDProfondeurMax
}
