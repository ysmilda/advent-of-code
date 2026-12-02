package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
	"time"

	"github.com/spf13/cobra"
)

type definition struct {
	Day  int
	Year int
}

//go:embed templates/day.tmpl
var dayTemplateContent string
var dayTemplate = template.Must(template.New("day").Parse(dayTemplateContent))

//go:embed templates/day_test.tmpl
var dayTestTemplateContent string
var dayTestTemplate = template.Must(template.New("day_test").Parse(dayTestTemplateContent))

func init() {
	var year, day int
	var sessionToken string

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate a new day, register it in days.go and fetch its input",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if day <= 0 {
				return fmt.Errorf("day should be set")
			}
			token := resolveSessionToken(sessionToken)
			if token == "" {
				return fmt.Errorf("session-token should be set (flag or AOC_SESSION), it is needed to fetch the input")
			}

			if err := generateDay(definition{Year: year, Day: day}); err != nil {
				return err
			}
			if err := updateDays(); err != nil {
				return err
			}
			return fetchInputs(token)
		},
	}
	cmd.Flags().IntVarP(&year, "year", "y", time.Now().Year(), "the year to generate for")
	cmd.Flags().IntVarP(&day, "day", "d", 0, "the day to generate for")
	cmd.Flags().StringVarP(&sessionToken, "session-token", "s", "", "the session token used to fetch the input (or set AOC_SESSION)")

	rootCmd.AddCommand(cmd)
}

func generateDay(def definition) error {
	path := filepath.Join("solutions", fmt.Sprint(def.Year), fmt.Sprintf("day%d", def.Day))
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("day %d of %d already exists", def.Day, def.Year)
	}

	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("unable to create directory: %w", err)
	}

	files := []struct {
		name string
		tmpl *template.Template
	}{
		{fmt.Sprintf("day%d.go", def.Day), dayTemplate},
		{fmt.Sprintf("day%d_test.go", def.Day), dayTestTemplate},
	}
	for _, f := range files {
		if err := renderToFile(filepath.Join(path, f.name), f.tmpl, def); err != nil {
			return err
		}
	}
	return nil
}

func renderToFile(path string, tmpl *template.Template, data any) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("unable to create file: %w", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("unable to execute template: %w", err)
	}
	return nil
}
