// Oraxia is a deterministic password generator: the same word and secret
// always produce the same password.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/atotto/clipboard"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// deps holds everything run needs from the outside world, so tests can
// replace it.
type deps struct {
	store         SecretStore
	prompt        PromptFunc
	copy          func(string) error
	migrationPath string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, deps{
		store:         keyringStore{},
		prompt:        terminalPrompt,
		copy:          clipboard.WriteAll,
		migrationPath: legacySecretFile,
	}))
}

func run(args []string, stdout, stderr io.Writer, d deps) int {
	fs := flag.NewFlagSet("oraxia", flag.ContinueOnError)
	fs.SetOutput(stderr)
	setFlag := fs.Bool("set", false, "prompt to set or change the stored secret and exit")
	versionFlag := fs.Bool("version", false, "print the version and exit")
	copyFlag := fs.Bool("copy", false, "copy the password to the clipboard instead of printing it")
	mode := fs.String("mode", ModeLegacy, "password style: legacy, alnum or symbols")
	length := fs.Int("length", 0, fmt.Sprintf("password length for alnum/symbols (%d-%d, default %d)", MinLength, MaxLength, DefaultLength))
	fs.Usage = func() { usage(stderr, fs) }

	words, err := parseInterspersed(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}

	switch {
	case *versionFlag:
		fmt.Fprintln(stdout, "oraxia", versionString())
		return 0

	case *setFlag:
		if len(words) != 0 {
			fmt.Fprintln(stderr, "--set does not take a word")
			return 2
		}
		if err := setSecret(d.store, d.prompt); err != nil {
			fmt.Fprintln(stderr, "Failed to set secret:", err)
			return 1
		}
		fmt.Fprintln(stderr, "Secret saved to keyring.")
		return 0
	}

	if len(words) != 1 {
		fs.Usage()
		return 2
	}

	// Validate flags before touching the keyring or prompting.
	if _, err := DeriveMode(nil, "", *mode, *length); err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 2
	}

	secret, err := getSecret(d.store, d.prompt, d.migrationPath)
	if err != nil {
		fmt.Fprintln(stderr, "Error obtaining secret:", err)
		return 1
	}

	password, err := DeriveMode(secret, words[0], *mode, *length)
	if err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 1
	}

	if *copyFlag {
		if err := d.copy(password); err != nil {
			fmt.Fprintln(stderr, "Failed to copy to clipboard:", err)
			fmt.Fprintln(stderr, "On Linux, install xclip, xsel or wl-clipboard.")
			return 1
		}
		fmt.Fprintln(stderr, "Password copied to clipboard.")
		return 0
	}

	fmt.Fprintln(stdout, password)
	return 0
}

// parseInterspersed parses flags that may appear before or after the word
// (e.g. "oraxia github --copy"). Everything after "--" is taken literally.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var words, rest []string
	for i, a := range args {
		if a == "--" {
			args, rest = args[:i], args[i+1:]
			break
		}
	}
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			break
		}
		words = append(words, fs.Arg(0))
		args = fs.Args()[1:]
	}
	return append(words, rest...), nil
}

func usage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintln(w, "Usage: oraxia [flags] <word>")
	fmt.Fprintln(w, "       oraxia --set")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Generates a deterministic password from <word> and your secret.")
	fmt.Fprintln(w, "On first run the secret is requested and stored in the OS keyring.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fs.PrintDefaults()
}

func versionString() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}
