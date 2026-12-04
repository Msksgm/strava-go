package cmd

import (
	"strings"
	"testing"
)

func TestActivitiesListCmdRun(t *testing.T) {
	cases := map[string]struct {
		from              string
		until             string
		wantErr           bool
		wantErrorContains []string
	}{
		"accepts a valid time range": {
			from:              "2023-11-14T22:13:20Z",
			until:             "2023-11-15T22:13:20Z",
			wantErr:           false,
			wantErrorContains: []string{},
		},
		"rejects equal start and end times": {
			from:              "2023-11-14T22:13:20Z",
			until:             "2023-11-14T22:13:20Z",
			wantErr:           true,
			wantErrorContains: []string{"must be after from"},
		},
		"rejects a reversed time range": {
			from:              "2023-11-15T22:13:20Z",
			until:             "2023-11-14T22:13:20Z",
			wantErr:           true,
			wantErrorContains: []string{"must be after from"},
		},
		"rejects an invalid from value": {
			from:              "invalid",
			until:             "2023-11-14T22:13:20Z",
			wantErr:           true,
			wantErrorContains: []string{"invalid --from:"},
		},
		"rejects an invalid until value": {
			from:              "2023-11-14T22:13:20Z",
			until:             "invalid",
			wantErr:           true,
			wantErrorContains: []string{"invalid --until:"},
		},
		"reports both errors when from and until are invalid": {
			from:              "invalid",
			until:             "invalid",
			wantErr:           true,
			wantErrorContains: []string{"invalid --from:", "invalid --until:"},
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			activitiesListCmd := ActivitiesListCmd{From: tt.from, Until: tt.until}

			err := activitiesListCmd.Run()

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error=%t, got %v", tt.wantErr, err)
			}
			if err != nil {
				for _, expected := range tt.wantErrorContains {
					if !strings.Contains(err.Error(), expected) {
						t.Errorf("expected error to contain %q, got %q", expected, err.Error())
					}
				}
			}
		})
	}
}
