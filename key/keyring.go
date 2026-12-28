package key

import (
	"errors"
	"fmt"

	"github.com/tmc/keyring"
)

const (
	keyringService  = "user"
	sessionTokenKey = "sessionToken"
	refreshTokenKey = "refreshToken"
)

func (a *KeyService) SaveTokens(sessionToken, refreshToken string) error {
	if err := keyring.Set(keyringService, sessionTokenKey, sessionToken); err != nil {
		fmt.Printf("Failed to save session token: %v\n", err)
		return fmt.Errorf("save session token: %w", err)
	}

	if err := keyring.Set(keyringService, refreshTokenKey, refreshToken); err != nil {
		fmt.Printf("Failed to save refresh token: %v\n", err)
		return fmt.Errorf("save refresh token: %w", err)
	}

	return nil
}

func LoadTokens() (string, string, error) {
	sessionToken, err := keyring.Get(keyringService, sessionTokenKey)
	if err != nil {
		fmt.Printf("Failed to load session token: %v\n", err)
		if errors.Is(err, keyring.ErrNotFound) {
			return "", "", fmt.Errorf("no session token found: %w", err)
		}
		return "", "", fmt.Errorf("load session token: %w", err)
	}

	refreshToken, err := keyring.Get(keyringService, refreshTokenKey)
	if err != nil {
		fmt.Printf("Failed to load refresh token: %v\n", err)
		if errors.Is(err, keyring.ErrNotFound) {
			return "", "", fmt.Errorf("no refresh token found: %w", err)
		}
		return "", "", fmt.Errorf("load refresh token: %w", err)
	}

	return sessionToken, refreshToken, nil
}
