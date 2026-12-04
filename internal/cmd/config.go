// Package cmd defines the commands and argument parsing for the strava CLI.
package cmd

import (
	"errors"
	"os"
)

func loadAccessToken() (string, error) {
	token, exists := os.LookupEnv("STRAVA_ACCESS_TOKEN")
	if !exists || token == "" {
		return "", errors.New("STRAVA_ACCESS_TOKEN is not defined")
	}
	return token, nil
}
