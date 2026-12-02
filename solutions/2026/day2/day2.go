package aoc2026day2

import (
	"strings"

	"github.com/ysmilda/Advent-of-code/foundation/solver"
)

type puzzle struct {
	input []byte
}

var pattern = []byte("roygbv")
var ring = len(pattern)

// index maps a colour byte to its position on the ring (r=0, o=1, y=2, g=3, b=4, v=5).
var index = func() (idx [256]int) {
	for i, c := range pattern {
		idx[c] = i
	}
	return idx
}()

// dist is the number of steps moving forward from one ring position to another.
// Landing on the same position takes a full lap.
func dist(from, to int) int {
	d := to - from
	if d <= 0 {
		d += ring
	}
	return d
}

func GetSolver() solver.Solver {
	return &puzzle{}
}

func (s puzzle) GetDay() int {
	return 2
}

func (s puzzle) Part1() (int, error) {
	prev, total := 0, 0
	for _, c := range s.input {
		cur := index[c]
		total += dist(prev, cur)
		prev = cur
	}

	return total, nil
}

func (s puzzle) Part2() (int, error) {
	steps := make([]int, ring)
	for _, c := range s.input {
		steps[index[c]]++
	}

	position := 0
	distance := steps[position] * ring
	for i := ring - 1; i > 0; i-- {
		if steps[i] != 0 {
			distance += dist(position, i) + (steps[i]-1)*ring
			position = i
		}
	}

	return distance, nil
}

func (s *puzzle) Parse(input string) {
	s.input = []byte(strings.Split(input, "\n")[0])
}
