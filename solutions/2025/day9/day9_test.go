package aoc2025day9

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/ysmilda/Advent-of-code/foundation/aocinput"
)

var testInput = `7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3`

func TestGetDay(t *testing.T) {
	solver := GetSolver()
	day := solver.GetDay()
	assert.Equal(t, 9, day)
}

func TestPart1(t *testing.T) {
	solver := puzzle{}
	solver.Parse(testInput)

	result, _ := solver.Part1()
	assert.Equal(t, 50, result)
}

func TestPart2(t *testing.T) {
	solver := puzzle{}
	solver.Parse(testInput)

	result, _ := solver.Part2()
	assert.Equal(t, 0, result)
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
