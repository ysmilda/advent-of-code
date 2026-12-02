package aoc2026day2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/ysmilda/Advent-of-code/foundation/aocinput"
)

func TestGetDay(t *testing.T) {
	solver := GetSolver()
	day := solver.GetDay()
	assert.Equal(t, 2, day)
}

func TestPart1(t *testing.T) {
	testcases := []struct {
		input  string
		output int
	}{
		{
			input:  "obbvb",
			output: 16,
		},
		{
			input:  "roygbv",
			output: 11,
		},
		{
			input:  "vbgyor",
			output: 30,
		},
		{
			input:  "vvvvvv",
			output: 35,
		},
	}

	for _, tc := range testcases {
		solver := puzzle{}
		solver.Parse(tc.input)

		result, _ := solver.Part1()
		assert.Equal(t, tc.output, result)
	}
}

func TestPart2(t *testing.T) {
	testcases := []struct {
		input  string
		output int
	}{
		{
			input:  "rybryb",
			output: 32,
		},
		{
			input:  "vrvbvg",
			output: 33,
		},
		{
			input:  "groovyyoyo",
			output: 55,
		},
		{
			input:  "roygbvroygbvroygbv",
			output: 103,
		},
	}

	for _, tc := range testcases {
		solver := puzzle{}
		solver.Parse(tc.input)

		result, _ := solver.Part2()
		assert.Equal(t, tc.output, result)
	}
}

func BenchmarkPart1(b *testing.B) {
	solver := puzzle{}
	solver.Parse(aocinput.Read(b))

	for b.Loop() {
		res, _ := solver.Part1()
		_ = res
	}
}
func BenchmarkPart2(b *testing.B) {
	solver := puzzle{}
	solver.Parse(aocinput.Read(b))

	for b.Loop() {
		res, _ := solver.Part2()
		_ = res
	}
}
