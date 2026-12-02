package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/ysmilda/Advent-of-code/foundation/aocinput"
	"github.com/ysmilda/Advent-of-code/foundation/aocstrconv"
)

func init() {
	var sessionToken string

	cmd := &cobra.Command{
		Use:   "fetch",
		Short: "Download missing puzzle inputs for every day in the solutions directory",
		Long: "Download the puzzle input for every year and day in the solutions directory.\n" +
			"Days that already have an input.txt are skipped. The token can also be\n" +
			"provided through the AOC_SESSION environment variable.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			token := resolveSessionToken(sessionToken)
			if token == "" {
				return fmt.Errorf("session-token should be set")
			}
			return fetchInputs(token)
		},
	}
	cmd.Flags().StringVarP(&sessionToken, "session-token", "s", "", "the session token to use for downloading the input")

	rootCmd.AddCommand(cmd)
}

// resolveSessionToken returns the flag value, falling back to the AOC_SESSION environment variable.
func resolveSessionToken(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	return os.Getenv("AOC_SESSION")
}

func fetchInputs(sessionToken string) error {
	years, err := os.ReadDir("solutions")
	if err != nil {
		return fmt.Errorf("unable to read directory: %w", err)
	}

	for _, year := range years {
		if !year.IsDir() {
			continue
		}

		yearPath := filepath.Join("solutions", year.Name())
		days, err := os.ReadDir(yearPath)
		if err != nil {
			return fmt.Errorf("unable to read directory: %w", err)
		}

		for _, day := range days {
			if !day.IsDir() {
				continue
			}

			yearInt := aocstrconv.MustAtoi(year.Name())
			dayInt := aocstrconv.MustAtoi(day.Name()[3:])

			if err := ensureInput(yearInt, dayInt, sessionToken); err != nil {
				return err
			}
		}
	}
	return nil
}

// ensureInput downloads the input of a single day unless it is already present on disk.
func ensureInput(year, day int, sessionToken string) error {
	if aocinput.Exists(year, day) {
		return nil
	}
	if sessionToken == "" {
		return fmt.Errorf("input for %d day %d is missing and no session-token is set (flag or AOC_SESSION)", year, day)
	}

	log.Printf("Fetching input for %d day %d", year, day)

	input, err := fetchInput(year, day, sessionToken)
	if err != nil {
		return err
	}

	if err := os.WriteFile(aocinput.Path(year, day), input, 0o644); err != nil {
		return fmt.Errorf("unable to write input to file: %w", err)
	}
	return nil
}

func fetchInput(year, day int, sessionToken string) ([]byte, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day), nil)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: sessionToken})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unable to get input: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unable to get input for %d day %d: %s", year, day, resp.Status)
	}

	input, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read input from response: %w", err)
	}

	// Strip the single trailing newline.
	if n := len(input); n > 0 && input[n-1] == '\n' {
		input = input[:n-1]
	}
	return input, nil
}
