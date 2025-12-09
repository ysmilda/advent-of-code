package aoc2025day8

import (
	"cmp"
	_ "embed"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/ysmilda/Advent-of-code/foundation/aocmath"
	"github.com/ysmilda/Advent-of-code/foundation/aocslices"
	"github.com/ysmilda/Advent-of-code/foundation/aocstrconv"
	"github.com/ysmilda/Advent-of-code/foundation/solver"
)

//go:embed input.txt
var inputFile string

type puzzle struct {
	input []coordinate
}

type coordinate struct {
	x, y, z int
}

type pair struct {
	a, b     coordinate
	distance float64
}

func (c coordinate) distance(o coordinate) float64 {
	return math.Abs(math.Sqrt(math.Pow(float64(c.x-o.x), 2) + math.Pow(float64(c.y-o.y), 2) + math.Pow(float64(c.z-o.z), 2)))
}

func GetSolver() solver.Solver {
	return &puzzle{}
}

func (s puzzle) GetTestInput() string {
	return inputFile
}

func (s puzzle) GetDay() int {
	return 8
}

func (s puzzle) Part1() (int, error) {
	return s.part1(1000)
}

func (s puzzle) part1(connections int) (int, error) {
	pairs := s.getSortedPairs()

	circuits, _ := s.solve(pairs, connections, nil)
	sizes := make([]int, 0, len(circuits))
	for _, circuit := range circuits {
		sizes = append(sizes, len(circuit))
	}

	slices.Sort(sizes)

	return sizes[len(sizes)-1] * sizes[len(sizes)-2] * sizes[len(sizes)-3], nil
}

func (s puzzle) Part2() (int, error) {
	pairs := s.getSortedPairs()

	_, pair := s.solve(pairs, len(pairs), func(circuits []map[coordinate]bool) bool {
		return len(circuits) == 1 && len(circuits[0]) == len(s.input)
	})

	return pair.a.x * pair.b.x, nil
}

func (s puzzle) solve(pairs []pair, connections int, exit func(circuits []map[coordinate]bool) bool) ([]map[coordinate]bool, pair) {
	circuits := []map[coordinate]bool{}
	for _, p := range pairs[:connections] {
		var addedTo map[coordinate]bool
		for i := 0; i < len(circuits); i++ {
			_, aok := circuits[i][p.a]
			_, bok := circuits[i][p.b]
			if aok || bok {
				if addedTo != nil {
					// This connection combines two circuits.
					maps.Copy(addedTo, circuits[i])
					circuits = aocslices.Remove(circuits, i)
					i--
				} else {
					circuits[i][p.a] = true
					circuits[i][p.b] = true
					addedTo = circuits[i]
				}
			}
		}

		if addedTo == nil {
			circuits = append(circuits, map[coordinate]bool{
				p.a: true,
				p.b: true,
			})
		}

		if exit != nil && exit(circuits) {
			return circuits, p
		}
	}

	return circuits, pairs[0]
}

func (s *puzzle) getSortedPairs() []pair {
	pairs := make([]pair, 0, aocmath.Pow(len(s.input), 2))
	for i, a := range s.input {
		for _, b := range s.input[i+1:] {
			pairs = append(pairs, pair{
				a:        a,
				b:        b,
				distance: a.distance(b),
			})
		}
	}

	slices.SortFunc(pairs, func(a, b pair) int {
		return cmp.Compare(a.distance, b.distance)
	})

	return pairs
}

func (s *puzzle) Parse(input string) {
	lines := strings.Split(input, "\n")
	result := make([]coordinate, 0, len(lines))

	for _, line := range lines {
		parts := strings.Split(line, ",")
		intParts := aocstrconv.MustAtoiSlice(parts)
		result = append(result, coordinate{intParts[0], intParts[1], intParts[2]})
	}

	s.input = result
}
