package aoc2026day1

import (
	_ "embed"
	"sort"
	"strings"

	"github.com/ysmilda/Advent-of-code/foundation/aocstrconv"
	"github.com/ysmilda/Advent-of-code/foundation/solver"
)

//go:embed input.txt
var inputFile string

type puzzle struct {
	input []int
}

func GetSolver() solver.Solver {
	return &puzzle{}
}

func (s puzzle) GetTestInput() string {
	return inputFile
}

func (s puzzle) GetDay() int {
	return 1
}

func (s puzzle) Part1() (int, error) {
	sum := 1

	ids := make(map[int]int, len(s.input))
	for _, id := range s.input {
		ids[id]++
	}

	slice := toSortedSlice(ids)
	for i := range 3 {
		sum *= slice[i].key
	}

	return sum, nil
}

func (s puzzle) Part2() (int, error) {
	sum := 1

	ids := make(map[int]int, len(s.input))
	for _, id := range s.input {
		ids[id]++
	}

	slice := toSortedSlice(ids)
	for i := len(slice) - 1; i >= len(slice)-3; i-- {
		sum *= slice[i].key
	}

	return sum, nil
}

func (s *puzzle) Parse(input string) {
	lines := strings.Split(input, "\n")
	s.input = make([]int, 0, len(lines))
	s.input = aocstrconv.MustAtoiSlice(lines)
}

type entry struct {
	key   int
	value int
}

func toSortedSlice(input map[int]int) []entry {
	output := make([]entry, 0, len(input))
	for k, v := range input {
		output = append(output, entry{k, v})
	}
	sort.Slice(output, func(i, j int) bool {
		return output[i].value > output[j].value
	})
	return output
}
