package day5

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func EvaluateBouttons(tousBouttons []Boutton) int {
	input := ""
	for _, b := range tousBouttons {
		input = b.Apply(input)
	}
	return EvaluateAllChemins(tousBouttons)
}

func EvaluateAllChemins(tousBouttons []Boutton) int {
	var res map[int]string = make(map[int]string)
	profondeur := 3
	input := ""
	x, _ := strconv.Atoi(input)
	if res[x] == "" {
		res[x] = "(no button)"
	}
	_evaluateAllChemins(tousBouttons, input, profondeur, res, "")

	keys := make([]int, 0, len(res))
	for k := range res {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	somme := 0
	for _, k := range keys {
		fmt.Println(k, res[k])
		somme += k
	}
	return somme
}

func _evaluateAllChemins(tousBouttons []Boutton, input string, profondeur int, res map[int]string, chemin string) {
	if profondeur == 0 {
		return
	}

	for _, b := range tousBouttons {
		newInput := b.Apply(input)
		x, _ := strconv.Atoi(newInput)
		if res[x] == "" {
			res[x] = chemin + b.String()
		}
		_evaluateAllChemins(tousBouttons, newInput, profondeur-1, res, chemin+b.String())
	}
}

var allResEvenWrong map[int]string = make(map[int]string)

func EvaluateAllCheminsV2(tousBouttons []Boutton) int {
	var res map[int]string = make(map[int]string)
	input := ""
	x, _ := strconv.Atoi(input)
	if res[x] == "" {
		res[x] = "(no button)"
		allResEvenWrong[x] = "(no button)"
	}
	_evaluateAllCheminsV2(tousBouttons, input, res, "")

	keys := make([]int, 0, len(res))
	for k := range res {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	somme := 0
	for _, k := range keys {
		// fmt.Println(k, res[k])
		fmt.Println(k)
		somme += k
	}
	return somme
}

func _evaluateAllCheminsV2(tousBouttons []Boutton, input string, res map[int]string, chemin string) {
	for _, b := range tousBouttons {
		newInput := b.Apply(input)
		x, _ := strconv.Atoi(newInput)

		if strings.Contains(allResEvenWrong[x], "#"+input+b.String()+"#") {
			return
		}
		allResEvenWrong[x] = allResEvenWrong[x] + "#" + input + b.String() + "#"

		if x >= 10000 {
			newInput = input
			x, _ = strconv.Atoi(newInput)
		}
		res[x] = chemin + b.String()
		_evaluateAllCheminsV2(tousBouttons, newInput, res, chemin+b.String())
	}
}
