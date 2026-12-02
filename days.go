package main

import (
	"github.com/ysmilda/Advent-of-code/foundation/solver"
	aoc2023day1 "github.com/ysmilda/Advent-of-code/solutions/2023/day1"
	aoc2023day10 "github.com/ysmilda/Advent-of-code/solutions/2023/day10"
	aoc2023day11 "github.com/ysmilda/Advent-of-code/solutions/2023/day11"
	aoc2023day2 "github.com/ysmilda/Advent-of-code/solutions/2023/day2"
	aoc2023day3 "github.com/ysmilda/Advent-of-code/solutions/2023/day3"
	aoc2023day4 "github.com/ysmilda/Advent-of-code/solutions/2023/day4"
	aoc2023day5 "github.com/ysmilda/Advent-of-code/solutions/2023/day5"
	aoc2023day6 "github.com/ysmilda/Advent-of-code/solutions/2023/day6"
	aoc2023day7 "github.com/ysmilda/Advent-of-code/solutions/2023/day7"
	aoc2023day8 "github.com/ysmilda/Advent-of-code/solutions/2023/day8"
	aoc2023day9 "github.com/ysmilda/Advent-of-code/solutions/2023/day9"
	aoc2024day1 "github.com/ysmilda/Advent-of-code/solutions/2024/day1"
	aoc2024day10 "github.com/ysmilda/Advent-of-code/solutions/2024/day10"
	aoc2024day11 "github.com/ysmilda/Advent-of-code/solutions/2024/day11"
	aoc2024day12 "github.com/ysmilda/Advent-of-code/solutions/2024/day12"
	aoc2024day2 "github.com/ysmilda/Advent-of-code/solutions/2024/day2"
	aoc2024day3 "github.com/ysmilda/Advent-of-code/solutions/2024/day3"
	aoc2024day4 "github.com/ysmilda/Advent-of-code/solutions/2024/day4"
	aoc2024day5 "github.com/ysmilda/Advent-of-code/solutions/2024/day5"
	aoc2024day6 "github.com/ysmilda/Advent-of-code/solutions/2024/day6"
	aoc2024day7 "github.com/ysmilda/Advent-of-code/solutions/2024/day7"
	aoc2024day8 "github.com/ysmilda/Advent-of-code/solutions/2024/day8"
	aoc2024day9 "github.com/ysmilda/Advent-of-code/solutions/2024/day9"
	aoc2025day1 "github.com/ysmilda/Advent-of-code/solutions/2025/day1"
	aoc2025day2 "github.com/ysmilda/Advent-of-code/solutions/2025/day2"
	aoc2025day3 "github.com/ysmilda/Advent-of-code/solutions/2025/day3"
	aoc2025day4 "github.com/ysmilda/Advent-of-code/solutions/2025/day4"
	aoc2025day5 "github.com/ysmilda/Advent-of-code/solutions/2025/day5"
	aoc2025day6 "github.com/ysmilda/Advent-of-code/solutions/2025/day6"
	aoc2025day7 "github.com/ysmilda/Advent-of-code/solutions/2025/day7"
	aoc2025day8 "github.com/ysmilda/Advent-of-code/solutions/2025/day8"
	aoc2025day9 "github.com/ysmilda/Advent-of-code/solutions/2025/day9"
	aoc2026day1 "github.com/ysmilda/Advent-of-code/solutions/2026/day1"
	aoc2026day2 "github.com/ysmilda/Advent-of-code/solutions/2026/day2"
)

func init() {
	solvers = map[int][]solver.Solver{
		2023: {
			aoc2023day1.GetSolver(),
			aoc2023day2.GetSolver(),
			aoc2023day3.GetSolver(),
			aoc2023day4.GetSolver(),
			aoc2023day5.GetSolver(),
			aoc2023day6.GetSolver(),
			aoc2023day7.GetSolver(),
			aoc2023day8.GetSolver(),
			aoc2023day9.GetSolver(),
			aoc2023day10.GetSolver(),
			aoc2023day11.GetSolver(),
		}, 2024: {
			aoc2024day1.GetSolver(),
			aoc2024day2.GetSolver(),
			aoc2024day3.GetSolver(),
			aoc2024day4.GetSolver(),
			aoc2024day5.GetSolver(),
			aoc2024day6.GetSolver(),
			aoc2024day7.GetSolver(),
			aoc2024day8.GetSolver(),
			aoc2024day9.GetSolver(),
			aoc2024day10.GetSolver(),
			aoc2024day11.GetSolver(),
			aoc2024day12.GetSolver(),
		}, 2025: {
			aoc2025day1.GetSolver(),
			aoc2025day2.GetSolver(),
			aoc2025day3.GetSolver(),
			aoc2025day4.GetSolver(),
			aoc2025day5.GetSolver(),
			aoc2025day6.GetSolver(),
			aoc2025day7.GetSolver(),
			aoc2025day8.GetSolver(),
			aoc2025day9.GetSolver(),
		}, 2026: {
			aoc2026day1.GetSolver(),
			aoc2026day2.GetSolver(),
		},
	}
}
