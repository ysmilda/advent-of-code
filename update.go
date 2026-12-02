package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"text/template"

	"github.com/spf13/cobra"
	"github.com/ysmilda/Advent-of-code/foundation/aocstrconv"
)

//go:embed templates/days.tmpl
var daysTemplateContent string
var daysTemplate = template.Must(template.New("days").Parse(daysTemplateContent))

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "update",
		Short: "Regenerate days.go so it includes every solution in the solutions directory",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateDays()
		},
	})
}

func updateDays() error {
	solutions := make(map[int][]int)

	years, err := os.ReadDir("solutions")
	if err != nil {
		return fmt.Errorf("unable to read directory: %w", err)
	}

	for _, year := range years {
		if !year.IsDir() {
			continue
		}

		yearInt := aocstrconv.MustAtoi(year.Name())

		days, err := os.ReadDir(filepath.Join("solutions", year.Name()))
		if err != nil {
			return fmt.Errorf("unable to read directory: %w", err)
		}

		for _, day := range days {
			if !day.IsDir() {
				continue
			}
			solutions[yearInt] = append(solutions[yearInt], aocstrconv.MustAtoi(day.Name()[3:]))
		}
	}

	for year := range solutions {
		slices.Sort(solutions[year])
	}

	if err := renderToFile("days.go", daysTemplate, solutions); err != nil {
		return err
	}

	if err := exec.Command("gofmt", "-w", "days.go").Run(); err != nil {
		return fmt.Errorf("unable to format days.go: %w", err)
	}
	return nil
}
