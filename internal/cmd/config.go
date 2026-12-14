// Package cmd defines the commands and argument parsing for the strava CLI.
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"

	"github.com/Msksgm/strava-go"
)

func loadAccessToken() (string, error) {
	token, exists := os.LookupEnv("STRAVA_ACCESS_TOKEN")
	if !exists || token == "" {
		return "", errors.New("STRAVA_ACCESS_TOKEN is not defined")
	}
	return token, nil
}

func tokenFilePath() (string, error) {
	dirPath, exists := os.LookupEnv("STRAVA_GO_CONFIG_DIR")
	var jsonPath string
	if exists && dirPath != "" {
		jsonPath = filepath.Join(dirPath, "tokens.json")
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		jsonPath = filepath.Join(home, ".config", "strava-go", "tokens.json")
	}

	return jsonPath, nil
}

func loadTokenFile(path string) (*oauth2.Token, error) {
	file, err := os.ReadFile(path) //nolint:gosec // G304: reading the user-configured token file
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(file, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

func saveTokenFile(path string, token *oauth2.Token) error {
	if token == nil {
		return errors.New("cannot save a nil token")
	}

	data, err := json.Marshal(token) //nolint:gosec // G117: persist OAuth tokens in a private 0600 file.
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(dir, ".tokens-*.tmp")
	if err != nil {
		return err
	}

	tempPath := tempFile.Name()
	defer os.Remove(tempPath) //nolint:errcheck // Best-effort cleanup; a successful rename removes the temporary path.

	if _, err := tempFile.Write(data); err != nil {
		return errors.Join(err, tempFile.Close())
	}

	if err := tempFile.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}

func loadOAuthToken(path string) (*oauth2.Token, error) {
	token, err := loadTokenFile(path)
	if err == nil {
		return token, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	refreshToken, exists := os.LookupEnv("STRAVA_REFRESH_TOKEN")
	if !exists || refreshToken == "" {
		return nil, errors.New("STRAVA_REFRESH_TOKEN is not defined")
	}
	return &oauth2.Token{
		RefreshToken: refreshToken,
	}, nil
}

func loadTokenSource() (strava.AccessTokenSource, error) {
	if _, exists := os.LookupEnv("STRAVA_ACCESS_TOKEN"); exists {
		accessToken, err := loadAccessToken()
		if err != nil {
			return nil, err
		}
		return strava.StaticTokenSource(accessToken), nil
	}

	path, err := tokenFilePath()
	if err != nil {
		return nil, err
	}
	token, err := loadOAuthToken(path)
	if err != nil {
		return nil, err
	}

	stravaClientID, exists := os.LookupEnv("STRAVA_CLIENT_ID")
	if !exists || stravaClientID == "" {
		return nil, errors.New("STRAVA_CLIENT_ID is not defined")
	}

	stravaClientSecret, exists := os.LookupEnv("STRAVA_CLIENT_SECRET")
	if !exists || stravaClientSecret == "" {
		return nil, errors.New("STRAVA_CLIENT_SECRET is not defined")
	}

	config := strava.OAuthConfig{
		ClientID:     stravaClientID,
		ClientSecret: stravaClientSecret,
		Token:        token,
		SaveToken: func(_ context.Context, token *oauth2.Token) error {
			return saveTokenFile(path, token)
		},
	}
	accessTokenSource, err := strava.NewOAuthTokenSource(&config)
	if err != nil {
		return nil, err
	}
	return accessTokenSource, nil
}
