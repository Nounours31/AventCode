package day6

import (
	"strconv"
)

// ------------------------------------------------
func runOnMap(allNodes []*node) int {
	table := buildMap(allNodes)
	max := table.ScanForProfondeur(nil)
	return max
}

func buildMap(allNode []*node) *Graph {
	grille := buildMapfromarray(allNode)
	return grille
}

func buildMapfromarray(x []*node) *Graph {
	retour := NewGraph()
	for _, oneNode := range x {
		y := retour.GetByName(strconv.Itoa(oneNode.value))
		if y == nil {
			y = NewNodeOfGraph(strconv.Itoa(oneNode.value))
			retour.AddNode(y)
		}

		for _, v := range oneNode.children {
			z := retour.GetByName(strconv.Itoa(v))
			if z == nil {
				z = NewNodeOfGraph(strconv.Itoa(v))
				retour.AddNode(z)
			}
			y.AddArc(z)
		}
		// fmt.Printf("-----------------------------------------------------------------------------------\nGraph \n%s", retour.String())
	}
	//fmt.Printf("-----------------------------------------------------------------------------------\nGraph \n%s", retour.String())
	return retour
}

func runOnMap2(allNodes []*node) int {
	table := buildMapfromarrayV2(allNodes)
	table.OrienteCarte()
	return 0
}

func buildMapfromarrayV2(x []*node) *GraphV2 {
	retour := NewGraphV2()
	for _, oneNode := range x {
		y := retour.GetByName(strconv.Itoa(oneNode.value))
		if y == nil {
			y = NewNodeOfGraphV2(strconv.Itoa(oneNode.value))
			retour.AddNode(y)
		}

		for _, v := range oneNode.children {
			z := retour.GetByName(strconv.Itoa(v))
			if z == nil {
				z = NewNodeOfGraphV2(strconv.Itoa(v))
				retour.AddNode(z)
			}
			y.AddArc(z)
		}
	}
	return retour
}
