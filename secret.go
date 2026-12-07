package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

const (
	keyringService = "oraxia"
	keyringUser    = "default"

	// legacySecretFile is migrated into the keyring (then deleted) if it is
	// found in the current directory. Older versions stored the secret there.
	legacySecretFile = "secret.txt"
)

var errEmptySecret = errors.New("empty secret")

// SecretStore persists the secret.
type SecretStore interface {
	Get() (string, error)
	Set(secret string) error
}

// keyringStore stores the secret in the OS keyring.
type keyringStore struct{}

func (keyringStore) Get() (string, error)    { return keyring.Get(keyringService, keyringUser) }
func (keyringStore) Set(secret string) error { return keyring.Set(keyringService, keyringUser, secret) }

// PromptFunc asks the user for a secret without echoing it.
type PromptFunc func(label string) (string, error)

// terminalPrompt reads a secret from the terminal with echo disabled. The
// prompt goes to stderr so stdout only ever carries the password.
func terminalPrompt(label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	b, err := term.ReadPassword(int(os.Stdin.Fd())) //nolint:gosec // Fd fits in int on all supported platforms
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// getSecret returns the stored secret. If none is stored, it migrates
// migrationPath into the store when that file exists, or else prompts for a
// new secret and stores it.
func getSecret(store SecretStore, prompt PromptFunc, migrationPath string) ([]byte, error) {
	if s, err := store.Get(); err == nil {
		if s = strings.TrimSpace(s); s != "" {
			return []byte(s), nil
		}
	}

	if migrationPath != "" {
		if b, err := os.ReadFile(migrationPath); err == nil { //nolint:gosec // path is the fixed legacySecretFile constant
			if s := strings.TrimSpace(string(b)); s != "" {
				// Best effort, as before: if the keyring is unavailable the
				// file is kept and the secret is still used for this run.
				if store.Set(s) == nil {
					_ = os.Remove(migrationPath)
				}
				return []byte(s), nil
			}
		}
	}

	s, err := readSecret(prompt, "Enter secret: ")
	if err != nil {
		return nil, err
	}
	if err := store.Set(s); err != nil {
		return nil, err
	}
	return []byte(s), nil
}

// setSecret prompts for a new secret and stores it.
func setSecret(store SecretStore, prompt PromptFunc) error {
	s, err := readSecret(prompt, "Enter new secret: ")
	if err != nil {
		return err
	}
	return store.Set(s)
}

func readSecret(prompt PromptFunc, label string) (string, error) {
	raw, err := prompt(label)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errEmptySecret
	}
	return s, nil
}
