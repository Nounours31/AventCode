package api

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	Replace = 0
	Off     = 1
	On      = 2

	replaceTxt = "toggle"
	offTxt     = "turn off"
	onTxt      = "turn on"
)

type coordonee struct {
	x int
	y int
}
type donnee struct {
	ordre int
	start coordonee
	end   coordonee
}

func Parser() *donnee {
	fichier, err := os.Open("./exemple1.txt")
	if err != nil {
		log.Fatal(err)
	}
	// Ferme automatiquement le fichier à la fin de la fonction
	defer fichier.Close()

	scanner := bufio.NewScanner(fichier)
	for scanner.Scan() {
		ligne := scanner.Text()

		tag, reste, err := readTag(ligne)
		from, reste, err := readFrom(reete)
		to, reste, err := readTo(rests)

		fmt.Println(ligne)
	}

	// Vérifie s'il y a eu une erreur pendant la lecture
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return nil
}

func readTag(s string) (int, string, error) {
	s = strings.Trim(s, " ")
	s = strings.ToLower(s)
	if strings.HasPrefix(s, offTxt) {
		return Off, strings.
	}
	
}