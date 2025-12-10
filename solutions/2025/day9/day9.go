package aoc2025day9

import (
	"cmp"
	_ "embed"
	"slices"
	"strings"

	"github.com/ysmilda/Advent-of-code/foundation/aocmath"
	"github.com/ysmilda/Advent-of-code/foundation/aocstrconv"
	"github.com/ysmilda/Advent-of-code/foundation/grid"
	"github.com/ysmilda/Advent-of-code/foundation/solver"
)

//go:embed input.txt
var inputFile string

type puzzle struct {
	input []grid.Coordinate
}

type pair struct {
	a, b grid.Coordinate
	area int
}

func GetSolver() solver.Solver {
	return &puzzle{}
}

func (s puzzle) GetTestInput() string {
	return inputFile
}

func (s puzzle) GetDay() int {
	return 9
}

func (s puzzle) Part1() (int, error) {
	pairs := make([]pair, 0, aocmath.Pow(len(s.input), 2))
	for i, a := range s.input {
		for _, b := range s.input[i+1:] {
			pairs = append(pairs, pair{
				a:    a,
				b:    b,
				area: a.Area(b),
			})
		}
	}

	slices.SortFunc(pairs, func(a, b pair) int {
		return cmp.Compare(a.area, b.area)
	})

	return pairs[len(pairs)-1].area, nil
}

func (s puzzle) Part2() (int, error) {
	sum := 0

	return sum, nil
}

func (s *puzzle) Parse(input string) {
	lines := strings.Split(input, "\n")
	result := make([]grid.Coordinate, 0, len(lines))

	for _, line := range lines {
		parts := strings.Split(line, ",")
		result = append(result, grid.NewCoordinate(
			aocstrconv.MustAtoi(parts[0]),
			aocstrconv.MustAtoi(parts[1]),
		))
	}

	s.input = result
}
