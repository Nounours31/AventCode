package day9

import "fmt"

const debug = true

type Position int

func (this Position) Oppose() Position {
	if this == N {
		return S
	}
	if this == S {
		return N
	}
	if this == E {
		return W
	}
	if this == W {
		return E
	}
	return N
}

type Status int

func (this Status) String() string {
	if this == Connecte {
		return "+"
	}
	if this == Ferme {
		return "*"
	}
	if this == Libre {
		return "="
	}
	return ""
}

type Type int

func (this Type) Prix() int {
	if this == TypeCnx_F {
		return 5
	}
	if this == TypeCnx_7 {
		return 7
	}
	if this == TypeCnx_Barre {
		return 2
	}
	if this == TypeCnx_Dieze {
		return 0
	}
	if this == TypeCnx_L {
		return 11
	}
	if this == TypeCnx_J {
		return 13
	}
	if this == TypeCnx_Tiret {
		return 3
	}
	if this == TypeCnx_Unknown {
		return 0
	}
	return 0
}

func (this Type) String() string {
	if this == TypeCnx_F {
		return "F"
	}
	if this == TypeCnx_7 {
		return "7"
	}
	if this == TypeCnx_Barre {
		return "|"
	}
	if this == TypeCnx_Dieze {
		return "#"
	}
	if this == TypeCnx_L {
		return "L"
	}
	if this == TypeCnx_J {
		return "J"
	}
	if this == TypeCnx_Tiret {
		return "-"
	}
	if this == TypeCnx_Unknown {
		return "."
	}
	return "$"
}

func TypeFromRune(c rune) Type {
	switch c {
	case rune('F'):
		return TypeCnx_F
	case rune('7'):
		return TypeCnx_7
	case rune('|'):
		return TypeCnx_Barre
	case rune('#'):
		return TypeCnx_Dieze
	case rune('L'):
		return TypeCnx_L
	case rune('J'):
		return TypeCnx_J
	case rune('-'):
		return TypeCnx_Tiret
	case rune('.'):
		return TypeCnx_Unknown
	}
	panic("cas non prevu")
}

const (
	N Position = iota
	S
	E
	W
	postionCount
)

const (
	Ferme Status = iota
	Libre
	Connecte
	statusCount
)

const (
	TypeCnx_F Type = iota
	TypeCnx_L
	TypeCnx_7
	TypeCnx_J
	TypeCnx_Tiret
	TypeCnx_Barre
	TypeCnx_Dieze
	TypeCnx_Unknown
	typeCount
)

type Coordonnee struct {
	x, y int
}

type Tuile struct {
	connectionStatus map[Position]Status
	connectionType   Type
	position         Coordonnee
}

func (this *Tuile) Next(g *Grille, marquees map[*Tuile]int) *Tuile {
	if this.GetType() == TypeCnx_Unknown {
		return nil
	}
	for position := range postionCount {
		if this.GetPort(position) == Connecte {
			t2 := this.GetTuileConnected(g, position)
			if marquees[t2] == 0 && t2.GetType() != TypeCnx_Unknown {
				return t2
			}
		}
	}
	return nil
}

func TuileFromChar(c rune) *Tuile {
	cnx := make(map[Position]Status)
	cnx[N] = Ferme
	cnx[S] = Ferme
	cnx[E] = Ferme
	cnx[W] = Ferme
	retour := Tuile{
		connectionStatus: cnx,
		position:         Coordonnee{x: 0, y: 0},
	}
	retour.SetType(TypeFromRune(c))
	return &retour
}

func (this *Tuile) GetTuileAdjacente(g *Grille) map[Position]*Tuile {
	x := this.position.x
	y := this.position.y
	retour := make(map[Position]*Tuile)
	retour[N] = g.Get(x, y-1)
	retour[S] = g.Get(x, y+1)
	retour[E] = g.Get(x+1, y)
	retour[W] = g.Get(x-1, y)
	return retour
}

func (this *Tuile) GetTuileConnected(g *Grille, p Position) *Tuile {
	x := this.position.x
	y := this.position.y

	var retour *Tuile = nil
	if p == N {
		retour = g.Get(x, y-1)
	}
	if p == S {
		retour = g.Get(x, y+1)
	}
	if p == E {
		retour = g.Get(x+1, y)
	}
	if p == W {
		retour = g.Get(x-1, y)
	}
	return retour
}

func (this *Tuile) GetType() Type {
	return this.connectionType
}

func (this *Tuile) SetType(t Type) {
	this.connectionType = t
	this.SetPort(E, Ferme)
	this.SetPort(W, Ferme)
	this.SetPort(S, Ferme)
	this.SetPort(N, Ferme)
	switch t {
	case TypeCnx_Unknown:
		this.connectionType = TypeCnx_Unknown
		this.SetPort(E, Libre)
		this.SetPort(W, Libre)
		this.SetPort(S, Libre)
		this.SetPort(N, Libre)
	case TypeCnx_F:
		this.connectionType = TypeCnx_F
		this.SetPort(S, Connecte)
		this.SetPort(E, Connecte)
	case TypeCnx_L:
		this.connectionType = TypeCnx_L
		this.SetPort(N, Connecte)
		this.SetPort(E, Connecte)
	case TypeCnx_7:
		this.connectionType = TypeCnx_7
		this.SetPort(S, Connecte)
		this.SetPort(W, Connecte)
	case TypeCnx_J:
		this.connectionType = TypeCnx_J
		this.SetPort(N, Connecte)
		this.SetPort(W, Connecte)
	case TypeCnx_Tiret:
		this.connectionType = TypeCnx_Tiret
		this.SetPort(E, Connecte)
		this.SetPort(W, Connecte)
	case TypeCnx_Barre:
		this.connectionType = TypeCnx_Barre
		this.SetPort(N, Connecte)
		this.SetPort(S, Connecte)
	case TypeCnx_Dieze:
		this.connectionType = TypeCnx_Dieze
	default:
		panic("Non prevu")
	}

}

func (this *Tuile) GetPort(pos Position) Status {
	return this.connectionStatus[pos]
}

func (this *Tuile) SetPort(pos Position, status Status) {
	this.connectionStatus[pos] = status
}

func (this *Tuile) String() string {
	retour := fmt.Sprintf("%1s [N:%1s, W:%1s, E:%1s, S:%1s]", this.connectionType, this.GetPort(N), this.GetPort(W), this.GetPort(E), this.GetPort(S))
	return retour
}
func (this *Tuile) StringSimplifie() string {
	retour := fmt.Sprintf("%1s", this.connectionType)
	return retour
}

func (this *Tuile) GetNbPortferme() int {
	return this._getNbPortOpen(Ferme)
}

func (this *Tuile) GetNbPortOpen() int {
	return this._getNbPortOpen(Libre)
}

func (this *Tuile) GetNbPortConnecte() int {
	return this._getNbPortOpen(Connecte)
}

func (this *Tuile) _getNbPortOpen(s Status) int {
	nbPort := 0
	for p := range postionCount {
		if this.GetPort(p) == s {
			nbPort++
		}
	}
	return nbPort
}

func (this *Tuile) ConnectPort() bool {
	modifFaite := false
	if this.GetType() != TypeCnx_Unknown {
		panic("Cannot change Type")
		// return modifFaite
	}
	// on connect si le status de port est:
	//	- 2 ferme et les deux autre libre ou cnx
	//  - 2 cnx
	cas1 := this.GetNbPortferme() == 2 && ((this.GetNbPortConnecte() + this.GetNbPortOpen()) == 2)
	cas2 := (this.GetNbPortConnecte() == 2)
	if !(cas1 || cas2) {
		fmt.Printf("Cannot connect\n")
		return modifFaite
	}
	if cas1 {
		if this.GetPort(N) != Ferme && this.GetPort(E) != Ferme {
			this.SetType(TypeCnx_L)
			this.SetPort(S, Ferme)
			this.SetPort(W, Ferme)
			modifFaite = true
		}
		if this.GetPort(N) != Ferme && this.GetPort(W) != Ferme {
			this.SetType(TypeCnx_J)
			this.SetPort(S, Ferme)
			this.SetPort(E, Ferme)
			modifFaite = true
		}
		if this.GetPort(N) != Ferme && this.GetPort(S) != Ferme {
			this.SetType(TypeCnx_Barre)
			this.SetPort(E, Ferme)
			this.SetPort(W, Ferme)
			modifFaite = true
		}
		if this.GetPort(S) != Ferme && this.GetPort(E) != Ferme {
			this.SetType(TypeCnx_F)
			this.SetPort(N, Ferme)
			this.SetPort(W, Ferme)
			modifFaite = true
		}
		if this.GetPort(S) != Ferme && this.GetPort(W) != Ferme {
			this.SetType(TypeCnx_7)
			this.SetPort(N, Ferme)
			this.SetPort(E, Ferme)
			modifFaite = true
		}
		if this.GetPort(E) != Ferme && this.GetPort(W) != Ferme {
			this.SetType(TypeCnx_Tiret)
			this.SetPort(S, Ferme)
			this.SetPort(N, Ferme)
			modifFaite = true
		}
	}
	if cas2 {
		if this.GetPort(N) == Connecte && this.GetPort(E) == Connecte {
			this.SetType(TypeCnx_L)
			this.SetPort(S, Ferme)
			this.SetPort(W, Ferme)
			modifFaite = true
		}
		if this.GetPort(N) == Connecte && this.GetPort(W) == Connecte {
			this.SetType(TypeCnx_J)
			this.SetPort(S, Ferme)
			this.SetPort(E, Ferme)
			modifFaite = true
		}
		if this.GetPort(N) == Connecte && this.GetPort(S) == Connecte {
			this.SetType(TypeCnx_Barre)
			this.SetPort(E, Ferme)
			this.SetPort(W, Ferme)
			modifFaite = true
		}
		if this.GetPort(S) == Connecte && this.GetPort(E) == Connecte {
			this.SetType(TypeCnx_F)
			this.SetPort(N, Ferme)
			this.SetPort(W, Ferme)
			modifFaite = true
		}
		if this.GetPort(S) == Connecte && this.GetPort(W) == Connecte {
			this.SetType(TypeCnx_7)
			this.SetPort(N, Ferme)
			this.SetPort(E, Ferme)
			modifFaite = true
		}
		if this.GetPort(E) == Connecte && this.GetPort(W) == Connecte {
			this.SetType(TypeCnx_Tiret)
			this.SetPort(S, Ferme)
			this.SetPort(N, Ferme)
			modifFaite = true
		}
	}
	return modifFaite
}

func (this *Tuile) GetNbConnectedPortAdjacent(g *Grille) int {
	nbPortConnecte := 0
	allAdjacente := this.GetTuileAdjacente(g)
	for pos, t := range allAdjacente {
		posInverse := pos.Oppose()

		if t != nil && t.GetPort(posInverse) == Connecte {
			nbPortConnecte++
		}
	}
	return nbPortConnecte
}

func (this *Tuile) ConnecttoConnectedPortAdjacentPort(g *Grille) {
	allAdjacente := this.GetTuileAdjacente(g)

	i := 0
	allPortToMap := [4]Position{}

	for pos, t := range allAdjacente {
		posInverse := pos.Oppose()

		if t != nil && t.GetPort(posInverse) == Connecte {
			allPortToMap[i] = pos
			i++
		}
	}
	if i > 1 {
		if this.GetType() != TypeCnx_Unknown {
			panic("Cannot change Type")
		}
		if allPortToMap[0] == N && allPortToMap[1] == E {
			this.SetType(TypeCnx_L)
		}
		if allPortToMap[0] == N && allPortToMap[1] == W {
			this.SetType(TypeCnx_J)
		}
		if allPortToMap[0] == N && allPortToMap[1] == S {
			this.SetType(TypeCnx_Barre)
		}
		if allPortToMap[0] == S && allPortToMap[1] == E {
			this.SetType(TypeCnx_F)
		}
		if allPortToMap[0] == S && allPortToMap[1] == W {
			this.SetType(TypeCnx_7)
		}
		if allPortToMap[0] == E && allPortToMap[1] == W {
			this.SetType(TypeCnx_Tiret)
		}
	}
}

type Grille [][]*Tuile

func (this *Grille) Get(x, y int) *Tuile {
	if y >= 0 && y < len(*this) {
		if x >= 0 && x < len((*this)[y]) {
			return (*this)[y][x]
		}
	}
	return nil
}

func (this *Grille) InitBord() {
	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]
			t.position.x = j
			t.position.y = i

			if j == 0 {
				t.SetPort(W, Ferme)
			}
			if j == (len((*this)[i]) - 1) {
				t.SetPort(E, Ferme)
			}

			if i == 0 {
				t.SetPort(N, Ferme)
			}
			if i == (len(*this) - 1) {
				t.SetPort(S, Ferme)
			}
		}
	}
}

func (this *Grille) InitContext() {
	/*
		for i := 0; i < len(*this); i++ {
			for j := 0; j < len((*this)[i]); j++ {
				t := (*this)[i][j]

				allTuileAdjcente := t.GetTuileAdjacente(this)

				for pos := range postionCount {
					s := t.GetPort(pos)
					if s == Ferme {
						positionOppose := pos.Oppose()
						if allTuileAdjcente[pos] != nil {
							allTuileAdjcente[pos].SetPort(positionOppose, Ferme)
						}
					}
				}
			}
		}*/
}

func (this *Grille) String() string {
	retour := ""
	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]
			retour += t.String()
		}
		retour += "\n"
	}
	return retour
}

func (this *Grille) StringSimplifie() string {
	retour := ""
	for i := 0; i < len(*this); i++ {
		if i == 0 {
			retour += "   "
			for k := 0; k < 10; k++ {
				retour += fmt.Sprintf("%1d", k)
			}
			retour += "\n"
			retour += "   vvvvvvvvvv"
			retour += "\n"
		}
		retour += fmt.Sprintf("%1d: ", i)
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]
			retour += t.StringSimplifie()
		}
		retour += "\n"
	}
	return retour
}

func (this *Grille) Propagate() error {
	fin := false
	finPropagation := false
	var err error = nil
	for !fin {
		for !finPropagation {
			finPropagation, err = _propagationDesPorts(this)
			if err != nil {
				return err
			}
		}
		fin = finPropagation
	}
	return nil
}

func _propagationDesPorts(this *Grille) (bool, error) {
	fin := true

	if debug {
		fmt.Printf("%s\n", this.StringSimplifie())
	}
	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]

			// si je ne suis pas unknown et que j'ai de ports ouvers KO
			if t.GetType() != TypeCnx_Unknown && t.GetNbPortOpen() != 0 && t.GetNbConnectedPortAdjacent(this) != 2 {
				panic("connexion invalide")
			}

			allTuileAdjcente := t.GetTuileAdjacente(this)

			// si un port est ferme, je dois ferme le port du voisin si le voisin est unknown
			for pos := range postionCount {
				s := t.GetPort(pos)
				if s == Ferme {
					positionOppose := pos.Oppose()
					if allTuileAdjcente[pos] != nil {
						if allTuileAdjcente[pos].GetType() == TypeCnx_Unknown {
							if allTuileAdjcente[pos].GetPort(positionOppose) != Ferme {
								allTuileAdjcente[pos].SetPort(positionOppose, Ferme)
								fin = false
							}
						} else {
							if allTuileAdjcente[pos].GetPort(positionOppose) != Ferme {
								return true, fmt.Errorf("cas impossibel de mofifier le status d'une tuime deja typee")
							}
						}
					}
				}
			}

			// si un port est connecter, je dois connecter le port du voisin si le voisin est unknown
			for pos := range postionCount {
				s := t.GetPort(pos)
				if s == Connecte {
					positionOppose := pos.Oppose()
					if allTuileAdjcente[pos] != nil {
						if allTuileAdjcente[pos].GetType() == TypeCnx_Unknown {
							if allTuileAdjcente[pos].GetPort(positionOppose) != Connecte {
								allTuileAdjcente[pos].SetPort(positionOppose, Connecte)
								fin = false
							}
						} else {
							if allTuileAdjcente[pos].GetPort(positionOppose) != Connecte {
								return true, fmt.Errorf("cas Impossible")
							}
						}
					}
				}
			}

			// j'ai deux ports ferme et je n'ai pas de type -> je connecte
			if t.GetType() == TypeCnx_Unknown {
				modifFaite := t.ConnectPort()
				fin = fin && !modifFaite
			}

		}
	}
	return fin, nil
}

func (this *Grille) Prix() int {
	prix := 0
	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			facteurPosition := 1 + j*1000 + i
			t := (*this)[i][j]
			prix += facteurPosition * t.GetType().Prix()
		}
	}
	return prix
}

func (this *Grille) GetNbDiezePod() int {
	nb := 0
	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]
			if t.GetType() == TypeCnx_Dieze {
				nb++
			}
		}
	}
	return nb
}

func (this *Grille) TailleGrille() int {
	out := this.GetNbDiezePod()
	return (len(*this) * len((*this)[0])) - out
}

func (this *Grille) TailleChemin() int {
	marquees := make(map[*Tuile]int)
	marquees[(*this)[0][0]] = 1
	chemin := fmt.Sprintf("%s", (*this)[0][0].StringSimplifie())
	retour := this._tailleChemin((*this)[0][0], 1, marquees, chemin)
	return retour
}

func (this *Grille) _tailleChemin(t *Tuile, taille int, marquees map[*Tuile]int, chemin string) int {
	t2 := t.Next(this, marquees)
	if t2 == nil {
		fmt.Printf("Chemin: %s\n", chemin)
		return taille
	}
	marquees[t2] = 1
	chemin += fmt.Sprintf("%s", t2.StringSimplifie())
	return this._tailleChemin(t2, taille+1, marquees, chemin)
}

var ModifedTuile map[*Tuile]int

func (this *Grille) Propagate2() bool {
	this.Propagate()
	v := this.TailleGrille()

	ModifedTuile = make(map[*Tuile]int)
	return this._propagate2(v, 1)
}

func (this *Grille) GetFirstUnknownTuile() *Tuile {
	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]
			if t.GetType() == TypeCnx_Unknown {
				return t
			}
		}
	}
	return nil
}

func (this *Grille) _propagate2(tailleGrille int, debugProfondeur int) bool {
	u := this.TailleChemin()
	v := tailleGrille
	if u == v {
		return true
	} else {
		fmt.Printf("Chemin: FL7JFL7JFL-J|F7L7LJ|7LFJ|7FJFJL|7-\n")
		fmt.Printf("Prof: %d - Dt: %d - Chemin Taille %d - Taille Grille %d", debugProfondeur, (v - u), u, v)
	}
	tuileAChange := this.GetFirstUnknownTuile()
	if tuileAChange == nil {
		return false
	}
	debugX := tuileAChange.position.x
	debugY := tuileAChange.position.y
	if debugX == debugY {
		debugX = 1
	}

	for typeTuile := range typeCount {
		tuileAChange.SetType(typeTuile)
		this.RemoveUID(UID)
		if err := this.Propagate(UID); err != nil {
			continue
		}

		if this._propagate2(tailleGrille, debugProfondeur+1) {
			return true
		}
	}
	return false
}
