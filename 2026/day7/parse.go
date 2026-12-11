package day7

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// Entry represents one key-value pair from an integer map.
type operation int

const (
	At operation = iota
	From
	Between
)

var regExpBoutton = map[operation]string{
	At:      `([A-Z]+) is at (([+\-]?[0-9]+),([+\-]?[0-9]+))`,
	From:    `([A-Z]+) is (([+\-]?[0-9]+),([+\-]?[0-9]+)) from ([A-Z]+)`,
	Between: `([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`,
}

type Chemin struct {
	o    operation
	Ope1 string
	Ope2 string
	Ope3 string
	Ope4 string
}

func NewChemin(o operation, op1, op2, op3, op4 string) *Chemin {
	return &Chemin{
		o:    o,
		Ope1: op1,
		Ope2: op2,
		Ope3: op3,
		Ope4: op4,
	}
}

type Coordonee struct {
	x       int
	y       int
	evaluee bool
}

func NewCoordonee(x, y int, evaluee bool) *Coordonee {
	return &Coordonee{x: x, y: y, evaluee: evaluee}
}

func (this *Coordonee) IsEvaluee() bool {
	return this != nil && this.evaluee
}

func (this *Coordonee) String() string {
	return fmt.Sprintf("(%d,%d,%t)", this.x, this.y, this.evaluee)
}

func (this *Coordonee) Add(c *Coordonee) *Coordonee {
	return NewCoordonee(this.x+c.x, this.y+c.y, true)
}

func (this *Coordonee) Between(c *Coordonee) *Coordonee {
	return NewCoordonee((this.x+c.x)/2, (this.y+c.y)/2, true)
}

func (this *Coordonee) Sub(c *Coordonee) *Coordonee {
	return NewCoordonee(this.x-c.x, this.y-c.y, true)
}

// Symetrique rend le symetrique de c par rapport a this : 2*this - c.
func (this *Coordonee) Symetrique(c *Coordonee) *Coordonee {
	return NewCoordonee(2*this.x-c.x, 2*this.y-c.y, true)
}

func SortByCheminement(c []Chemin) {
	slices.SortFunc(c, func(a, b Chemin) int {
		data, err := json.Marshal(a)
		if err != nil {
			return 0
		}
		aHash := sha256.Sum256(data)

		data, err = json.Marshal(b)
		if err != nil {
			return 0
		}
		bHash := sha256.Sum256(data)

		if a.o == b.o {
			return bytes.Compare(aHash[:], bHash[:])
		} else {
			if a.o == At {
				return 1
			}
			if a.o == From {
				if b.o == At {
					return -1
				}
				if b.o == From {
					return bytes.Compare(aHash[:], bHash[:])
				}
				return 1
			}
			if a.o == Between {
				if b.o == At {
					return -1
				}
				if b.o == From {
					return -1
				}
				return bytes.Compare(aHash[:], bHash[:])
			}
		}
		return 0
	})
}

// ParseFile reads integers separated by carriage returns and counts their occurrences.
func ParseFile(path string) ([]*Chemin, error) {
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
	result := make([]*Chemin, 0)
	for _, line := range lines {
		result = append(result, ParseOperation(line))
	}
	return result, nil
}

func ParseOperation(line string) *Chemin {
	for o, pattern := range regExpBoutton {
		operande1 := ""
		operande2 := ""
		operande3 := ""
		operande4 := ""
		re := regexp.MustCompile(pattern)
		if matched, _ := regexp.MatchString(pattern, line); matched {
			switch o {
			case At:
				matches := re.FindStringSubmatch(line)
				operande1 = matches[1]
				operande2 = matches[3]
				operande3 = matches[4]
				return NewChemin(At, operande1, operande2, operande3, operande4)

			case From:
				matches := re.FindStringSubmatch(line)
				operande1 = matches[1]
				operande2 = matches[3]
				operande3 = matches[4]
				operande4 = matches[5]
				return NewChemin(From, operande1, operande2, operande3, operande4)

			case Between:
				matches := re.FindStringSubmatch(line)
				operande1 = matches[1]
				operande2 = matches[2]
				operande3 = matches[3]
				return NewChemin(Between, operande1, operande2, operande3, operande4)

			default:
				panic("Unknown operation")
			}
		}
	}
	return NewChemin(At, "0", "0", "0", "0")
}
