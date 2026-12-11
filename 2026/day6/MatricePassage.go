package day6

import "fmt"

// MatricePassage est la matrice homogene qui donne les coordonnees dans R1 d'un point de R0 :
// (x1, y1, 1) = M * (x0, y0, 1).
type MatricePassage [3][3]int

// NewMatricePassage calcule la matrice qui envoie chaque point p[i] (dans R0) sur q[i] (dans R1).
// Les 3 points ne doivent pas etre alignes.
func NewMatricePassage(p, q [3][2]int) MatricePassage {
	// vecteurs (p0,p1) et (p0,p2) dans R0, et leurs images (q0,q1) et (q0,q2) dans R1
	ux, uy := p[1][0]-p[0][0], p[1][1]-p[0][1]
	vx, vy := p[2][0]-p[0][0], p[2][1]-p[0][1]
	u1x, u1y := q[1][0]-q[0][0], q[1][1]-q[0][1]
	v1x, v1y := q[2][0]-q[0][0], q[2][1]-q[0][1]

	det := ux*vy - uy*vx
	if det == 0 {
		panic("Points de reference alignes")
	}

	// partie lineaire : A = [u1 v1] * inverse([u v])
	a := u1x*vy - v1x*uy
	b := v1x*ux - u1x*vx
	c := u1y*vy - v1y*uy
	d := v1y*ux - u1y*vx
	if a%det != 0 || b%det != 0 || c%det != 0 || d%det != 0 {
		panic("Matrice de passage non entiere, verifier les noeuds de reference")
	}
	a, b, c, d = a/det, b/det, c/det, d/det

	// translation : q0 = A * p0 + t
	return MatricePassage{
		{a, b, q[0][0] - (a*p[0][0] + b*p[0][1])},
		{c, d, q[0][1] - (c*p[0][0] + d*p[0][1])},
		{0, 0, 1},
	}
}

func (this MatricePassage) Applique(x, y int) (int, int) {
	return this[0][0]*x + this[0][1]*y + this[0][2],
		this[1][0]*x + this[1][1]*y + this[1][2]
}

func (this MatricePassage) String() string {
	retour := ""
	for _, ligne := range this {
		retour += fmt.Sprintf("|%4d %4d %4d |\n", ligne[0], ligne[1], ligne[2])
	}
	return retour
}
