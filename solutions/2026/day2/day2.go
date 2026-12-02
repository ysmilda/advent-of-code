package aoc2026day2

import (
	_ "embed"
	"slices"
	"strings"

	"github.com/ysmilda/Advent-of-code/foundation/solver"
)

//go:embed input.txt
var inputFile string

type puzzle struct {
	input []byte
}

var pattern = []byte("roygbv")

type step struct{ source, destination byte }

func GetSolver() solver.Solver {
	return &puzzle{}
}

func (s puzzle) GetTestInput() string {
	return inputFile
}

func (s puzzle) GetDay() int {
	return 2
}

func (s puzzle) Part1() (int, error) {
	lut := createLUT(pattern)
	distance := 0
	for _, s := range s.input {
		distance += lut[step{
			source:      pattern[distance%len(pattern)],
			destination: s,
		}]
	}

	return distance, nil
}

func (s puzzle) Part2() (int, error) {
	distance := 0

	steps := make([]int, len(pattern))
	for _, s := range s.input {
		steps[slices.Index(pattern, s)]++
	}

	position := 0
	lut := createLUT(pattern)
	distance += (steps[position] * len(pattern))
	for i := len(pattern) - 1; i > 0; i-- {
		if steps[i] != 0 {
			distance += lut[step{
				source:      pattern[position],
				destination: pattern[i],
			}]
			distance += ((steps[i] - 1) * len(pattern))
			position = i
		}
	}

	return distance, nil
}

func (s *puzzle) Parse(input string) {
	s.input = []byte(strings.Split(input, "\n")[0])
}

func createLUT(pattern []byte) map[step]int {
	LUT := make(map[step]int)

	for i, source := range pattern {
		for j, destination := range pattern {
			distance := j - i
			if distance <= 0 {
				distance = len(pattern) + distance
			}
			LUT[step{
				source:      source,
				destination: destination,
			}] = distance
		}
	}

	return LUT
}
