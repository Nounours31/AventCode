package main

import (
	"fmt"
	"os"
	"sfa/day6/api"
)

const (
	Taille_grille = 1000
)

func main() {
	fmt.Fprintf(os.Stdout, "Coucou")

	var grille [Taille_grille][Taille_grille]bool

	for i := 0; i < len(grille); i++ {
		for j := 0; j < len(grille[i]); j++ {
			grille[i][j] = false
		}
	}

	ordres := api.Parser()
	if ordres == nil {
		return
	}

}
