package strava

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	cases := map[string]struct {
		clientConfig ClientConfig
		expectedErr  error
	}{
		"token source is required": {
			clientConfig: ClientConfig{},
			expectedErr:  ErrTokenSourceRequired,
		},
	}
	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			client, err := NewClient(tt.clientConfig)
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
			}
			if err != nil && client != nil {
				t.Fatal("expected nil client on error")
			}
		})
	}
}

func TestStaticTokenSource(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	expiredCtx, cancelDeadline := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelDeadline()

	cases := map[string]struct {
		ctx         context.Context
		accessToken string
		expectedErr error
	}{
		"empty token": {
			ctx: context.Background(),
		},
		"canceled context": {
			ctx:         canceledCtx,
			accessToken: "test-token",
			expectedErr: context.Canceled,
		},
		"expired deadline": {
			ctx:         expiredCtx,
			accessToken: "test-token",
			expectedErr: context.DeadlineExceeded,
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			source := StaticTokenSource(tt.accessToken)
			token, err := source.AccessToken(tt.ctx)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			// Empty tokens have no sentinel error; do not depend on message text.
			if tt.expectedErr != nil && !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
			}
			if token != "" {
				t.Fatal("expected an empty token on error")
			}
		})
	}
}
