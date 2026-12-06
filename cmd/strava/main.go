// Command strava provides a command-line interface to the Strava API.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/alecthomas/kong"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/Msksgm/strava-go/internal/tracing"

	"github.com/Msksgm/strava-go/internal/cmd"
)

var CLI struct {
	Activities cmd.ActivitiesCmd `cmd:"" help:"Manage activities."`
}

func main() {
	os.Exit(run())
}

func run() int {
	ctx := context.Background()
	shutdown, err := tracing.Init(ctx, "strava-go")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}

	ctx, span := tracing.Tracer().Start(ctx, "main")
	finish := func() {
		span.End()
		if err := shutdown(ctx); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "failed to shut down tracing:", err)
		}
	}
	defer finish()

	CLI.Activities.List.HTTPClient = &http.Client{
		Timeout:   30 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	kongCtx := kong.Parse(&CLI,
		kong.BindFor[context.Context](ctx),
		kong.BindFor[io.Writer](os.Stdout),
		kong.Exit(func(code int) {
			if code != 0 {
				tracing.SetSpanError(
					span,
					fmt.Errorf("command exited with status %d", code),
				)
			}
			finish()
			os.Exit(code)
		}),
	)
	if err := kongCtx.Run(); err != nil {
		tracing.SetSpanError(span, err)
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
