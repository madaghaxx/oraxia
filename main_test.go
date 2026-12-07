package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

type result struct {
	code           int
	stdout, stderr string
}

func runWith(t *testing.T, d deps, args ...string) result {
	t.Helper()
	if d.store == nil {
		d.store = &fakeStore{secret: "testsecret"}
	}
	if d.prompt == nil {
		d.prompt = failPrompt(t)
	}
	if d.copy == nil {
		d.copy = func(string) error { t.Fatal("copy should not be called"); return nil }
	}
	if d.migrationPath == "" {
		d.migrationPath = filepath.Join(t.TempDir(), "secret.txt")
	}
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut, d)
	return result{code, out.String(), errOut.String()}
}

func TestRunPrintsPasswordOnly(t *testing.T) {
	r := runWith(t, deps{}, "github")
	if r.code != 0 || r.stdout != "tGZV+/noEPbNtPv16Yd9aw==\n" || r.stderr != "" {
		t.Fatalf("got %+v", r)
	}
}

func TestRunFlagsAfterWord(t *testing.T) {
	r := runWith(t, deps{}, "github", "--mode", "alnum", "--length=12")
	if r.code != 0 || r.stdout != "yt90PLw9A2b3\n" {
		t.Fatalf("got %+v", r)
	}
	r = runWith(t, deps{}, "--mode=symbols", "github")
	if r.code != 0 || r.stdout != "!QYIC0uDlsaH+Z#i^m3%\n" {
		t.Fatalf("got %+v", r)
	}
}

func TestRunDoubleDash(t *testing.T) {
	r := runWith(t, deps{}, "--", "-weird")
	if want := Derive([]byte("testsecret"), "-weird") + "\n"; r.code != 0 || r.stdout != want {
		t.Fatalf("got %+v, want stdout %q", r, want)
	}
}

func TestRunUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"a", "b"},
		{"--nope", "github"},
		{"--set", "github"},
		{"--length", "20", "github"},           // length with legacy mode
		{"--mode", "bogus", "github"},          // unknown mode
		{"--mode", "alnum", "-length=5", "gh"}, // too short
		{"--mode", "alnum", "-length=x", "gh"}, // not a number
	} {
		r := runWith(t, deps{}, args...)
		if r.code != 2 || r.stdout != "" || r.stderr == "" {
			t.Errorf("args %q: got %+v, want exit 2 with message on stderr", args, r)
		}
	}
}

func TestRunHelp(t *testing.T) {
	r := runWith(t, deps{}, "-h")
	if r.code != 0 || !strings.Contains(r.stderr, "Usage: oraxia") || r.stdout != "" {
		t.Fatalf("got %+v", r)
	}
}

func TestRunVersion(t *testing.T) {
	r := runWith(t, deps{}, "--version")
	if r.code != 0 || !strings.HasPrefix(r.stdout, "oraxia ") {
		t.Fatalf("got %+v", r)
	}
}

func TestRunSet(t *testing.T) {
	var calls int
	store := &fakeStore{secret: "old"}
	r := runWith(t, deps{store: store, prompt: fakePrompt("new", nil, &calls)}, "--set")
	if r.code != 0 || store.secret != "new" || r.stdout != "" {
		t.Fatalf("got %+v, stored %q", r, store.secret)
	}

	r = runWith(t, deps{store: store, prompt: fakePrompt("", nil, &calls)}, "--set")
	if r.code != 1 || !strings.Contains(r.stderr, "Failed to set secret") {
		t.Fatalf("got %+v", r)
	}
}

func TestRunSecretError(t *testing.T) {
	var calls int
	r := runWith(t, deps{store: &fakeStore{}, prompt: fakePrompt("", errors.New("no tty"), &calls)}, "github")
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "no tty") {
		t.Fatalf("got %+v", r)
	}
}

func TestRunInvalidFlagsDoNotPrompt(t *testing.T) {
	// failPrompt (the default) aborts the test if a prompt happens.
	r := runWith(t, deps{store: &fakeStore{}}, "--mode", "bogus", "github")
	if r.code != 2 {
		t.Fatalf("got %+v", r)
	}
}

func TestRunCopy(t *testing.T) {
	var copied string
	r := runWith(t, deps{copy: func(s string) error { copied = s; return nil }}, "--copy", "github")
	if r.code != 0 || r.stdout != "" || copied != "tGZV+/noEPbNtPv16Yd9aw==" {
		t.Fatalf("got %+v, copied %q", r, copied)
	}

	r = runWith(t, deps{copy: func(string) error { return errors.New("no clipboard") }}, "github", "--copy")
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "no clipboard") {
		t.Fatalf("got %+v", r)
	}
}
