package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/zalando/go-keyring"
)

// fakeStore is an in-memory SecretStore.
type fakeStore struct {
	secret string
	getErr error
	setErr error
	sets   int
}

func (f *fakeStore) Get() (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	if f.secret == "" {
		return "", keyring.ErrNotFound
	}
	return f.secret, nil
}

func (f *fakeStore) Set(s string) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.secret = s
	f.sets++
	return nil
}

// fakePrompt returns a PromptFunc that answers with reply and records calls.
func fakePrompt(reply string, err error, calls *int) PromptFunc {
	return func(string) (string, error) {
		*calls++
		return reply, err
	}
}

func failPrompt(t *testing.T) PromptFunc {
	return func(string) (string, error) {
		t.Fatal("prompt should not be called")
		return "", nil
	}
}

func TestGetSecretFromStore(t *testing.T) {
	store := &fakeStore{secret: "  stored  \n"}
	got, err := getSecret(store, failPrompt(t), filepath.Join(t.TempDir(), "secret.txt"))
	if err != nil || string(got) != "stored" {
		t.Fatalf("got %q, %v; want %q", got, err, "stored")
	}
	if store.sets != 0 {
		t.Error("store should not be written")
	}
}

func TestGetSecretMigratesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(path, []byte("  from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := &fakeStore{}
	got, err := getSecret(store, failPrompt(t), path)
	if err != nil || string(got) != "from-file" {
		t.Fatalf("got %q, %v; want %q", got, err, "from-file")
	}
	if store.secret != "from-file" {
		t.Errorf("store has %q, want %q", store.secret, "from-file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("secret file should be deleted after migration")
	}
}

func TestGetSecretKeepsFileIfStoreFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(path, []byte("from-file"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := &fakeStore{setErr: errors.New("no keyring")}
	got, err := getSecret(store, failPrompt(t), path)
	if err != nil || string(got) != "from-file" {
		t.Fatalf("got %q, %v; want %q", got, err, "from-file")
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("secret file must not be deleted when the keyring write fails")
	}
}

func TestGetSecretPrompts(t *testing.T) {
	var calls int
	store := &fakeStore{}
	got, err := getSecret(store, fakePrompt(" typed \n", nil, &calls), filepath.Join(t.TempDir(), "missing.txt"))
	if err != nil || string(got) != "typed" {
		t.Fatalf("got %q, %v; want %q", got, err, "typed")
	}
	if calls != 1 || store.secret != "typed" {
		t.Errorf("calls=%d stored=%q", calls, store.secret)
	}
}

func TestGetSecretPromptsWhenFileEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(path, []byte("  \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var calls int
	got, err := getSecret(&fakeStore{}, fakePrompt("typed", nil, &calls), path)
	if err != nil || string(got) != "typed" || calls != 1 {
		t.Fatalf("got %q, %v, calls=%d", got, err, calls)
	}
}

func TestGetSecretErrors(t *testing.T) {
	var calls int
	if _, err := getSecret(&fakeStore{}, fakePrompt("   ", nil, &calls), ""); !errors.Is(err, errEmptySecret) {
		t.Errorf("empty prompt: err = %v, want errEmptySecret", err)
	}
	promptErr := errors.New("not a terminal")
	if _, err := getSecret(&fakeStore{}, fakePrompt("", promptErr, &calls), ""); !errors.Is(err, promptErr) {
		t.Errorf("prompt failure: err = %v, want %v", err, promptErr)
	}
	setErr := errors.New("keyring locked")
	if _, err := getSecret(&fakeStore{setErr: setErr}, fakePrompt("x", nil, &calls), ""); !errors.Is(err, setErr) {
		t.Errorf("store failure: err = %v, want %v", err, setErr)
	}
}

func TestSetSecret(t *testing.T) {
	var calls int
	store := &fakeStore{secret: "old"}
	if err := setSecret(store, fakePrompt(" new ", nil, &calls)); err != nil {
		t.Fatal(err)
	}
	if store.secret != "new" {
		t.Errorf("stored %q, want %q", store.secret, "new")
	}
	if err := setSecret(store, fakePrompt("", nil, &calls)); !errors.Is(err, errEmptySecret) {
		t.Errorf("err = %v, want errEmptySecret", err)
	}
	if store.secret != "new" {
		t.Error("empty input must not overwrite the secret")
	}
}

func TestKeyringStore(t *testing.T) {
	keyring.MockInit()
	var s keyringStore
	if _, err := s.Get(); !errors.Is(err, keyring.ErrNotFound) {
		t.Fatalf("Get on empty keyring: %v", err)
	}
	if err := s.Set("abc"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(); err != nil || got != "abc" {
		t.Fatalf("Get = %q, %v", got, err)
	}
}
