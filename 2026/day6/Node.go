package day6

import (
	"fmt"
	"slices"
)

const (
	NON_MARQUE = 9999999999
)

type NodeOfGraph struct {
	nom        string
	val        int
	profondeur int
	marque     bool
	nbArc      int
	arc        [4]*NodeOfGraph
}

func (this *NodeOfGraph) GetMinProfondeurNoeudAjacent() int {
	min := NON_MARQUE
	for _, x := range this.arc {
		if x != nil {
			if x.marque && min > x.profondeur {
				min = x.profondeur
			}
		}
	}
	if min == NON_MARQUE {
		return -1
	}
	return min
}

func (this *NodeOfGraph) HasUnNoeudAdjacentDeProf(i int) bool {
	for _, x := range this.arc {
		if x != nil {
			if x.marque && i == x.profondeur {
				return true
			}
		}
	}
	return false
}

func NewNodeOfGraph(nom string) *NodeOfGraph {
	retour := NodeOfGraph{
		nom:        nom,
		val:        0,
		profondeur: NON_MARQUE,
		marque:     false,
		nbArc:      0,
		arc:        [4]*NodeOfGraph{},
	}
	retour.nom = nom
	return &retour
}

func (this *NodeOfGraph) AddArc(n *NodeOfGraph) *NodeOfGraph {
	if n != nil {
		this.AddArcOriente(n)
		n.AddArcOriente(this)
	}
	return this
}

func (this *NodeOfGraph) AddArcOriente(n *NodeOfGraph) *NodeOfGraph {
	if n != nil {
		if !slices.Contains(this.arc[:], n) {
			this.arc[this.nbArc] = n
			this.nbArc++
		}
	}
	return this
}

func (this *NodeOfGraph) IsMarque() bool {
	return this.marque
}
func (this *NodeOfGraph) Marque(i int) {
	this.marque = true
	this.profondeur = i
}

func (this *NodeOfGraph) String() string {
	retour := ""
	sss := ""
	for i, x := range this.arc {
		if x != nil {
			if i == 0 {
				sss = fmt.Sprintf("[%4d:%s", i, x.nom)
			} else {
				sss = fmt.Sprintf("%s|%4d:%s", sss, i, x.nom)
			}
		}
	}
	sss += "]"
	retour = fmt.Sprintf("nom:%s - prof:%d - val:%d - nbArc:%d/%s", this.nom, this.profondeur, this.val, this.nbArc, sss)
	return retour
}
