package day9

import "fmt"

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

	Ferme Status = iota
	Libre
	Connecte
	statusCount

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

func (this *Tuile) ConnectOpenPort() {
	this._connectOpenPort(Libre)
}

func (this *Tuile) ConnectConnectedPort() {
	this._connectOpenPort(Connecte)
}

func (this *Tuile) _connectOpenPort(s Status) {
	if this.GetType() != TypeCnx_Unknown {
		panic("Cannot change Type")
	}
	if this.GetPort(N) == s && this.GetPort(E) == s {
		this.SetType(TypeCnx_L)
		this.SetPort(S, Ferme)
		this.SetPort(W, Ferme)
	}
	if this.GetPort(N) == s && this.GetPort(W) == s {
		this.SetType(TypeCnx_J)
		this.SetPort(S, Ferme)
		this.SetPort(E, Ferme)
	}
	if this.GetPort(N) == s && this.GetPort(S) == s {
		this.SetType(TypeCnx_Barre)
		this.SetPort(E, Ferme)
		this.SetPort(W, Ferme)
	}
	if this.GetPort(S) == s && this.GetPort(E) == s {
		this.SetType(TypeCnx_F)
		this.SetPort(N, Ferme)
		this.SetPort(W, Ferme)
	}
	if this.GetPort(S) == s && this.GetPort(W) == s {
		this.SetType(TypeCnx_7)
		this.SetPort(N, Ferme)
		this.SetPort(E, Ferme)
	}
	if this.GetPort(E) == s && this.GetPort(W) == s {
		this.SetType(TypeCnx_Tiret)
		this.SetPort(S, Ferme)
		this.SetPort(N, Ferme)
	}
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

func (this *Grille) Propagate() {
	fin := false
	finPropagation := false
	for !fin {
		for !finPropagation {
			finPropagation = _propagationDesPorts(this)
			finPropagation = _propagationDesTypes(this)
		}
	}
}

func _propagationDesPorts(this *Grille) bool {
	fin := true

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
								panic("impossibel de mofifier le status d'une tuime deja typee")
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
								panic("impossibel de mofifier le status d'une tuime deja typee V2")
							}
						}
					}
				}
			}

			// j'ai uniquement 2 ports connecte alors si je suis unknown je change de type
			if t.GetType() == TypeCnx_Unknown && t.GetNbPortOpen() == 2 && t.GetNbPortConnecte() == 0 {
				t.ConnectOpenPort()
				fin = false
			}

			// j'ai uniquement 2 ports connecte alors si je suis unknown je change de type
			if t.GetType() == TypeCnx_Unknown && t.GetNbPortConnecte() == 2 {
				t.ConnectConnectedPort()
				fin = false
			}

			// j'ai uniquement 2 ports connecte alors si je suis unknown je change de type
			if t.GetType() == TypeCnx_Unknown && t.GetNbPortConnecte() == 1 {
				t.ConnectConnectedPort()
				fin = false
			}
		}
	}
	return fin
}

func _propagationDesTypes(this *Grille) bool {
	fin := true

	for i := 0; i < len(*this); i++ {
		for j := 0; j < len((*this)[i]); j++ {
			t := (*this)[i][j]

			if t.GetType() != TypeCnx_Unknown {
				continue

			}
			// j'ai uniquement 2 ports connecte alors si je suis unknown je change de type
			if t.GetNbPortOpen() == 2 && t.GetNbPortConnecte() == 0 {
				t.ConnectOpenPort()
				fin = false
			}

			// j'ai 2 ports connecte alors si je suis unknown je change de type
			if t.GetNbPortConnecte() == 2 {
				t.ConnectConnectedPort()
				fin = false
			}

			// j'ai uniquement 2 ports connecte alors si je suis unknown je change de type
			if t.GetNbPortConnecte() == 1 && t.GetNbPortOpen() == 1 {
				t.ConnectConnectedPort()
				fin = false
			}
		}
	}
	return fin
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
