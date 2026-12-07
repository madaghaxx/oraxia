package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

// Password modes.
const (
	ModeLegacy  = "legacy"
	ModeAlnum   = "alnum"
	ModeSymbols = "symbols"
)

// Length limits for the non-legacy modes.
const (
	DefaultLength = 20
	MinLength     = 12
	MaxLength     = 64
)

const (
	lowerChars  = "abcdefghijklmnopqrstuvwxyz"
	upperChars  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars  = "0123456789"
	symbolChars = "!@#$%^&*-_=+"
)

// maxAttempts bounds the retry loop used to satisfy character-class
// requirements. Even at MinLength an attempt succeeds about 70% of the time,
// so this limit is never reached in practice.
const maxAttempts = 1000

// Derive returns the original ("legacy") Oraxia password for word: the first
// 16 bytes of HMAC-SHA256(secret, word), base64-encoded with padding.
//
// The output of this function must never change: existing users depend on it
// to regenerate passwords they already use. derive_test.go pins it with
// golden vectors.
func Derive(secret []byte, word string) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(word))
	return base64.StdEncoding.EncodeToString(h.Sum(nil)[:16])
}

type charsetSpec struct {
	alphabet string
	required []string // each class must appear at least once
}

var modeSpecs = map[string]charsetSpec{
	ModeAlnum: {
		alphabet: upperChars + lowerChars + digitChars,
		required: []string{upperChars, lowerChars, digitChars},
	},
	ModeSymbols: {
		alphabet: upperChars + lowerChars + digitChars + symbolChars,
		required: []string{upperChars, lowerChars, digitChars, symbolChars},
	},
}

// DeriveMode returns the password for word in the given mode. For ModeLegacy
// it is identical to Derive and length must be 0. For other modes length must
// be in [MinLength, MaxLength], or 0 for DefaultLength.
func DeriveMode(secret []byte, word, mode string, length int) (string, error) {
	if mode == ModeLegacy {
		if length != 0 {
			return "", errors.New("--length cannot be used with the legacy mode")
		}
		return Derive(secret, word), nil
	}

	spec, ok := modeSpecs[mode]
	if !ok {
		return "", fmt.Errorf("unknown mode %q (want %s, %s or %s)", mode, ModeLegacy, ModeAlnum, ModeSymbols)
	}
	if length == 0 {
		length = DefaultLength
	}
	if length < MinLength || length > MaxLength {
		return "", fmt.Errorf("length must be between %d and %d, got %d", MinLength, MaxLength, length)
	}

	for attempt := uint32(0); attempt < maxAttempts; attempt++ {
		pw := generate(secret, word, mode, length, attempt, spec.alphabet)
		if hasAllClasses(pw, spec.required) {
			return pw, nil
		}
	}
	return "", errors.New("could not generate a password meeting the requirements")
}

// generate draws length characters from alphabet using a deterministic byte
// stream keyed by secret. Rejection sampling keeps the distribution uniform.
func generate(secret []byte, word, mode string, length int, attempt uint32, alphabet string) string {
	s := &stream{secret: secret, prefix: streamPrefix(word, mode, length, attempt)}
	n := len(alphabet)
	limit := 256 - 256%n // accept bytes below limit to avoid modulo bias

	var b strings.Builder
	b.Grow(length)
	for b.Len() < length {
		v := int(s.next())
		if v < limit {
			b.WriteByte(alphabet[v%n])
		}
	}
	return b.String()
}

// streamPrefix builds an unambiguous, domain-separated HMAC message prefix:
// "oraxia/v2" || len(mode) || mode || len(word) || word || length || attempt.
func streamPrefix(word, mode string, length int, attempt uint32) []byte {
	var p []byte
	p = append(p, "oraxia/v2"...)
	p = binary.BigEndian.AppendUint32(p, uint32(len(mode))) //nolint:gosec // mode is one of a few short constants
	p = append(p, mode...)
	p = binary.BigEndian.AppendUint32(p, uint32(len(word))) //nolint:gosec // a command-line argument cannot reach 4 GiB
	p = append(p, word...)
	p = binary.BigEndian.AppendUint32(p, uint32(length)) //nolint:gosec // length is validated to [MinLength, MaxLength]
	p = binary.BigEndian.AppendUint32(p, attempt)
	return p
}

// stream yields HMAC-SHA256(secret, prefix || block) for block = 0, 1, 2, ...
type stream struct {
	secret []byte
	prefix []byte
	block  uint32
	buf    []byte
}

func (s *stream) next() byte {
	if len(s.buf) == 0 {
		h := hmac.New(sha256.New, s.secret)
		h.Write(s.prefix)
		h.Write(binary.BigEndian.AppendUint32(nil, s.block))
		s.buf = h.Sum(nil)
		s.block++
	}
	c := s.buf[0]
	s.buf = s.buf[1:]
	return c
}

func hasAllClasses(pw string, classes []string) bool {
	for _, class := range classes {
		if !strings.ContainsAny(pw, class) {
			return false
		}
	}
	return true
}
