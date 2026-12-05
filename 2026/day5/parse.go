package day5

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Entry represents one key-value pair from an integer map.
type operation int

const (
	Append operation = iota
	Multipli
	Divise
	Remplace
	Octale
	Bksp
)

var regExpBoutton = map[operation]string{
	Append:   `\[(\d)+\]`,
	Multipli: `\[\*\s*(\d)+\]`,
	Divise:   `\[\/\s*(\d)+\]`,
	Remplace: `\[(\d)+\s*\->\s*(\d)+\]`,
	Octale:   `\[oct\]`,
	Bksp:     `\[bksp\]`,
}

type Boutton struct {
	O         operation
	Operande1 int
	Operande2 int
}

func NewBoutton(o operation, operande1, operande2 int) *Boutton {
	return &Boutton{
		O:         o,
		Operande1: operande1,
		Operande2: operande2,
	}
}

func (b *Boutton) String() string {
	retour := ""
	switch b.O {
	case Append:
		retour = fmt.Sprintf("[%1d]", b.Operande1)
	case Multipli:
		retour = fmt.Sprintf("[*%1d]", b.Operande1)
	case Divise:
		retour = fmt.Sprintf("[/%1d]", b.Operande1)
	case Remplace:
		retour = fmt.Sprintf("[%1d->%1d]", b.Operande1, b.Operande2)
	case Octale:
		retour = fmt.Sprintf("[oct]")
	case Bksp:
		retour = fmt.Sprintf("[bksp]")
	default:
		panic(fmt.Sprintf("[Unknown operation: %d]", b.O))
	}
	return retour
}

func (b *Boutton) Apply(inputX string) string {
	var retour string
	var x int
	input := inputX
	if len(input) == 0 {
		x = 0
	} else {
		x, _ = strconv.Atoi(input)
	}
	if x == 0 {
		input = "0"
	}

	retour = ""
	switch b.O {
	case Append:
		if x == 0 {
			retour = strconv.Itoa(b.Operande1)
		} else {
			retour = input + strconv.Itoa(b.Operande1)
		}
	case Multipli:
		retour = strconv.Itoa(x * b.Operande1)
	case Divise:
		retour = strconv.Itoa(x / b.Operande1)
	case Remplace:
		retour = strings.ReplaceAll(input, strconv.Itoa(b.Operande1), strconv.Itoa(b.Operande2))
	case Octale:
		retour = strconv.FormatInt(int64(x), 8)
	case Bksp:
		if len(input) > 0 {
			retour = input[:len(input)-1]
		} else {
			retour = "0"
		}
	default:
		panic(fmt.Sprintf("[Unknown operation: %d]", b.O))
	}
	return retour
}

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) ([][]Boutton, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}
	defer file.Close()
	dat, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}

	// Split the file content by carriage returns
	lines := strings.Split(strings.TrimSpace(string(dat)), "\r\n")

	// Convert each line to a byte slice
	result := make([][]Boutton, 0)
	for i, line := range lines {
		result = append(result, make([]Boutton, 0))

		x := strings.ReplaceAll(line, " ", "")
		bouttonAsStrings := strings.Split(x, "][")

		for _, c := range bouttonAsStrings {
			if !strings.HasPrefix(c, "[") {
				c = "[" + c
			}
			if !strings.HasSuffix(c, "]") {
				c = c + "]"
			}
			result[i] = append(result[i], ParseBoutton(c))
		}
	}
	return result, nil
}

func ParseBoutton(boutton string) Boutton {
	for o, pattern := range regExpBoutton {
		if matched, _ := regexp.MatchString(pattern, boutton); matched {
			switch o {
			case Append:
				operande1 := extractOperande(boutton, pattern)
				return *NewBoutton(Append, operande1, -1)
			case Multipli:
				operande1 := extractOperande(boutton, pattern)
				return *NewBoutton(Multipli, operande1, -1)
			case Divise:
				operande1 := extractOperande(boutton, pattern)
				return *NewBoutton(Divise, operande1, -1)
			case Remplace:
				operande1, operande2 := extractOperandes(boutton, pattern)
				return *NewBoutton(Remplace, operande1, operande2)
			case Octale:
				return *NewBoutton(Octale, 0, -1)
			case Bksp:
				return *NewBoutton(Bksp, 0, -1)
			default:
				panic("Unknown operation")
			}
		}
	}
	return *NewBoutton(Append, 0, 0)
}

func extractOperandes(boutton, pattern string) (int, int) {
	x, y := _extractOperandes(boutton, pattern, 2)
	return x, y
}

func extractOperande(boutton, pattern string) int {
	x, _ := _extractOperandes(boutton, pattern, 1)
	return x
}

func _extractOperandes(boutton, pattern string, numOperands int) (int, int) {
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(boutton)
	if len(matches) < numOperands+1 {
		panic("Invalid boutton format")
	}
	operande1, err := strconv.Atoi(matches[1])
	if err != nil {
		panic("Invalid operand 1 values")
	}

	operande2 := -1
	if numOperands > 1 {
		operande2, err = strconv.Atoi(matches[2])
		if err != nil {
			panic("Invalid operand 2 values")
		}
	}
	return operande1, operande2
}
