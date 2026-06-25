package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

func main() {
	setFlag := flag.Bool("set", false, "Prompt to set or change the stored secret and exit")
	flag.Parse()

	if *setFlag {
		if err := setSecretInteractive(); err != nil {
			fmt.Println("Failed to set secret:", err)
			os.Exit(1)
		}
		fmt.Println("Secret saved to keyring.")
		return
	}

	if flag.NArg() != 1 {
		fmt.Println("Usage: oraxia [--set] <word>")
		fmt.Println("Generates a secure password based on the provided word.")
		fmt.Println("On first run the program will ask for a secret and store it securely in the OS keyring.")
		os.Exit(1)
	}
	secret, err := getSecret()
	if err != nil {
		fmt.Println("Error obtaining secret:", err)
		os.Exit(1)
	}

	// Use the single input word
	input := flag.Arg(0)

	// Compute HMAC-SHA256
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(input))
	hash := h.Sum(nil)

	// Take first 16 bytes for 128-bit security (shorter password)
	shortHash := hash[:16]

	// Encode to base64 for a printable password
	password := base64.StdEncoding.EncodeToString(shortHash)

	fmt.Println(password)
}

const (
	service = "oraxia"
	user    = "default"
)

func getSecret() ([]byte, error) {
	s, err := keyring.Get(service, user)
	if err == nil && strings.TrimSpace(s) != "" {
		return []byte(strings.TrimSpace(s)), nil
	}

	if _, statErr := os.Stat("secret.txt"); statErr == nil {
		b, err := os.ReadFile("secret.txt")
		if err == nil {
			secret := strings.TrimSpace(string(b))
			if secret != "" {
				_ = keyring.Set(service, user, secret)
				_ = os.Remove("secret.txt")
				return []byte(secret), nil
			}
		}
	}

	fmt.Print("Enter secret: ")
	byteSecret, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return nil, err
	}
	secret := strings.TrimSpace(string(byteSecret))
	if secret == "" {
		return nil, fmt.Errorf("empty secret")
	}
	if err := keyring.Set(service, user, secret); err != nil {
		return nil, err
	}
	return []byte(secret), nil
}

func setSecretInteractive() error {
	fmt.Print("Enter new secret: ")
	byteSecret, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return err
	}
	secret := strings.TrimSpace(string(byteSecret))
	if secret == "" {
		return fmt.Errorf("empty secret")
	}
	if err := keyring.Set(service, user, secret); err != nil {
		return err
	}
	return nil
}
