// Package cmd defines the commands and argument parsing for the strava CLI.
package cmd

import (
	"errors"
	"fmt"
	"time"
)

// ActivitiesCmd groups the activity subcommands.
type ActivitiesCmd struct {
	List ActivitiesListCmd `cmd:"" help:"List activities."`
}

// ActivitiesListCmd defines the flags for listing activities within a time range.
type ActivitiesListCmd struct {
	From  string `required:"" help:"Start time in RFC3339 format (inclusive)."`
	Until string `required:"" help:"End time in RFC3339 format (exclusive)."`
}

// Run validates the activity listing time range.
func (c *ActivitiesListCmd) Run() error {
	errs := make([]error, 0, 2)
	from, err := time.Parse(time.RFC3339, c.From)
	if err != nil {
		errs = append(errs, fmt.Errorf("invalid --from: %w", err))
	}
	until, err := time.Parse(time.RFC3339, c.Until)
	if err != nil {
		errs = append(errs, fmt.Errorf("invalid --until: %w", err))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if !from.Before(until) {
		return fmt.Errorf("until %v must be after from %v", until, from)
	}
	return nil
}
