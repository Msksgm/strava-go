// Package cmd defines the commands and argument parsing for the strava CLI.
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2"

	"github.com/Msksgm/strava-go"
	"github.com/Msksgm/strava-go/internal/tracing"
)

// ActivitiesCmd groups the activity subcommands.
type ActivitiesCmd struct {
	List ActivitiesListCmd `cmd:"" help:"List activities."`
}

// ActivitiesListCmd defines the flags for listing activities within a time range.
type ActivitiesListCmd struct {
	From       string       `required:"" help:"Start time in RFC3339 format (inclusive)."`
	Until      string       `required:"" help:"End time in RFC3339 format (exclusive)."`
	HTTPClient *http.Client `kong:"-"`
}

// Run validates the activity listing time range.
func (c *ActivitiesListCmd) Run(ctx context.Context, out io.Writer) (err error) {
	ctx, span := tracing.Tracer().Start(ctx, "activities_list")
	defer func() {
		tracing.SetSpanError(span, err)
		span.End()
	}()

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

	tokenSource, err := loadTokenSource()
	if err != nil {
		return err
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, httpClient)

	client, err := strava.NewClient(strava.ClientConfig{
		HTTPClient:  httpClient,
		TokenSource: tokenSource,
	})
	if err != nil {
		return err
	}

	activities, _, err := client.ListAllActivities(
		ctx,
		strava.ListAllActivitiesOptions{
			Before: &until,
			After:  &from,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to list activities: %w", err)
	}

	encoder := json.NewEncoder(out)
	if err := encoder.Encode(activities); err != nil {
		return fmt.Errorf("failed to write activities: %w", err)
	}

	return nil
}
