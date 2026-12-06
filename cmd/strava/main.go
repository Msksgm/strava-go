// Command strava provides a command-line interface to the Strava API.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/alecthomas/kong"

	"github.com/Msksgm/strava-go/internal/cmd"
)

var CLI struct {
	Activities cmd.ActivitiesCmd `cmd:"" help:"Manage activities."`
}

func main() {
	kongCtx := kong.Parse(&CLI,
		kong.BindFor[io.Writer](os.Stdout),
	)
	if err := kongCtx.Run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
