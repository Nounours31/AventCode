package day6

import (
	"fmt"
	"slices"
)

const (
	NON_MARQUE_V2 = 9999999999
)

type NodeOfGraphV2 struct {
	nom    string
	x, y   int
	marque bool
	nbArc  int
	arc    [4]*NodeOfGraphV2
}

func NewNodeOfGraphV2(nom string) *NodeOfGraphV2 {
	retour := NodeOfGraphV2{
		nom:    nom,
		x:      -1,
		y:      -1,
		marque: false,
		nbArc:  0,
		arc:    [4]*NodeOfGraphV2{},
	}
	retour.nom = nom
	return &retour
}

func (this *NodeOfGraphV2) AddArc(n *NodeOfGraphV2) *NodeOfGraphV2 {
	if n != nil {
		this.AddArcOriente(n)
		n.AddArcOriente(this)
	}
	return this
}

func (this *NodeOfGraphV2) AddArcOriente(n *NodeOfGraphV2) *NodeOfGraphV2 {
	if n != nil {
		if !slices.Contains(this.arc[:], n) {
			this.arc[this.nbArc] = n
			this.nbArc++
		}
	}
	return this
}

func (this *NodeOfGraphV2) IsMarque() bool {
	return this.marque
}
func (this *NodeOfGraphV2) Marque(x, y int) {
	this.marque = true
	this.x = x
	this.y = y
}

func (this *NodeOfGraphV2) String() string {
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
	retour = fmt.Sprintf("nom:%s - (x,y):(%d,%d) - nbArc:%d/%s", this.nom, this.x, this.y, this.nbArc, sss)
	return retour
}

func (this *NodeOfGraphV2) HasUnNoeudAdjacentDeCoordonnee(x, y int) bool {
	return false
}
