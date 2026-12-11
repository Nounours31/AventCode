package day8

import "math"

// ------------------------------------------------
func GenerePwd(x *infos) string {
	return _generePwd(x.seed, 1, x)
}

func inverser(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func _generePwd(code string, rang int, x *infos) string {
	fin := false
	y := ""
	for !fin {
		if len(code) > (x.start + x.length) {
			y = code[x.start-1 : x.start-1+x.length]
			break
		}

		subcode := code[rang-1 : 2*rang-1]
		invertSubcode := inverser(subcode)

		code += invertSubcode
		rang++
	}
	return y
}

func GenerePwd2(x *infos) string {
	return _generePwd2(x.seed, x)
}

func _generePwd2(code string, x *infos) string {
	start := x.start
	L0 := len(code)

	pwd := make([]byte, x.length)

	// Pour toutes les cellule du mot de passe trouver d'ou elle arrive
	for i := range x.length {
		p := start + i - 1
		r := PositionPrecedente(p, L0)
		for r >= L0 {
			r = PositionPrecedente(r, L0)
		}
		pwd[i] = code[r]
	}

	return string(pwd)
}

func PositionPrecedente(p int, L0 int) int {
	// 1. Calcul de n
	// p = L0 + n(n-1)/2 ==> n**2 -n + 2 (L0 - p) = 0
	//		==> DELTA = b**2 - 4 ac = 1 + 4 * 1 * (2 (L0 - p))
	//		==> n = (-b + sqrt(DELTA)) / 2a
	delta := 1.0 + 8.0*float64(p-L0)
	n := int(1+math.Sqrt(delta)) / 2
	r := 2*(n-1) - p + L0 + (n * (n - 1) / 2)

	return r
}
