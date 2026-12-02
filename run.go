package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/ysmilda/Advent-of-code/foundation/aocinput"
	"github.com/ysmilda/Advent-of-code/foundation/solver"
)

// solvers is populated by the generated days.go.
var solvers map[int][]solver.Solver

func init() {
	var year, day int
	var sessionToken string

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the solutions of a year, or of a single day",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, ok := solvers[year]
			if !ok {
				return fmt.Errorf("year %d not implemented yet", year)
			}

			token := resolveSessionToken(sessionToken)

			ran := false
			for _, solver := range s {
				if day == 0 || solver.GetDay() == day {
					if err := executeSolver(year, solver, token); err != nil {
						return err
					}
					ran = true
				}
			}

			if !ran {
				return fmt.Errorf("day %d not implemented yet", day)
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&year, "year", "y", time.Now().Year(), "the year to run")
	cmd.Flags().StringVarP(&sessionToken, "session-token", "s", "", "the session token used to fetch missing inputs (or set AOC_SESSION)")
	cmd.Flags().IntVarP(&day, "day", "d", 0, "the day to run, when set to 0 all days of the year are run")

	rootCmd.AddCommand(cmd)
}

func executeSolver(year int, solver solver.Solver, sessionToken string) error {
	day := solver.GetDay()

	if err := ensureInput(year, day, sessionToken); err != nil {
		return err
	}
	input, err := aocinput.Load(year, day)
	if err != nil {
		return fmt.Errorf("unable to read input for %d day %d: %w", year, day, err)
	}

	printDay(day)

	stopParse := startTimer()
	solver.Parse(input)
	printParse(stopParse())

	stopPart1 := startTimer()
	solution, err := solver.Part1()
	if err != nil {
		fmt.Printf("Failed to solve part 1 of day %d: %s\n", solver.GetDay(), err)
	}
	printPart(1, solution, stopPart1())

	stopPart2 := startTimer()
	solution, err = solver.Part2()
	if err != nil {
		fmt.Printf("Failed to solve part 2 of day %d: %s\n", solver.GetDay(), err)
	}
	printPart(2, solution, stopPart2())

	return nil
}

func printDay(day int) {
	fmt.Printf("Day %d:\n", day)
}

func printPart(part int, solution int, duration time.Duration) {
	fmt.Printf("\tPart %d:\n\t\tsolution:\t%d\n\t\truntime:\t%s\n", part, solution, duration.String())
}

func printParse(duration time.Duration) {
	fmt.Printf("\tParsing:\n\t\truntime:\t%s\n", duration.String())
}
