package main

import (
	"strings"
	"testing"
)

// Golden vectors for the legacy mode, recorded from the original
// implementation (and cross-checked with
// `printf github | openssl dgst -sha256 -hmac testsecret -binary | head -c16 | base64`).
//
// DO NOT EDIT THESE. If this test fails, the change would alter every password
// users have already generated.
var legacyGolden = []struct {
	secret, word, want string
}{
	{"testsecret", "github", "tGZV+/noEPbNtPv16Yd9aw=="},
	{"testsecret", "gmail", "6vAR+aCY9G3mM+106XD/jQ=="},
	{"testsecret", "", "iDoTafqJ28QLMkltvsQXQg=="},
	{"another secret!", "github", "VFfJbMI4Gss5oa2vdVw2yA=="},
	{"testsecret", "héllo-wörld-日本", "3KlG4mIIVnGc17o8xZ2UuA=="},
	{"testsecret", "a-very-long-word-that-goes-on-and-on-and-on-for-quite-a-while-1234567890", "aY5mvjTCU3BKc90rHf+ASQ=="},
}

// Golden vectors for the alnum and symbols modes. DO NOT EDIT once released.
var modeGolden = []struct {
	secret, word, mode string
	length             int
	want               string
}{
	{"testsecret", "github", ModeAlnum, 0, "nVnzx8hj6Vwjyafjtjn9"},
	{"testsecret", "github", ModeAlnum, 12, "yt90PLw9A2b3"},
	{"testsecret", "github", ModeSymbols, 0, "!QYIC0uDlsaH+Z#i^m3%"},
	{"testsecret", "github", ModeSymbols, 32, "M=uN03gL9n-LAcFRB&eQXBbkz2bgYbuF"},
	{"another secret!", "gmail", ModeSymbols, 16, "4UBJUpsY^jdHe4bU"},
	{"testsecret", "héllo-wörld-日本", ModeAlnum, 64, "k3arZODC3e2RchAZe5jkLjTsi2tMCsqdPGuB1gRGswmeVTC9ptiLQeT5tbz3Dn8o"},
}

func TestDeriveGolden(t *testing.T) {
	for _, tc := range legacyGolden {
		if got := Derive([]byte(tc.secret), tc.word); got != tc.want {
			t.Errorf("Derive(%q, %q) = %q, want %q", tc.secret, tc.word, got, tc.want)
		}
		got, err := DeriveMode([]byte(tc.secret), tc.word, ModeLegacy, 0)
		if err != nil || got != tc.want {
			t.Errorf("DeriveMode(%q, %q, legacy) = %q, %v, want %q", tc.secret, tc.word, got, err, tc.want)
		}
	}
}

func TestDeriveModeGolden(t *testing.T) {
	for _, tc := range modeGolden {
		got, err := DeriveMode([]byte(tc.secret), tc.word, tc.mode, tc.length)
		if err != nil || got != tc.want {
			t.Errorf("DeriveMode(%q, %q, %s, %d) = %q, %v, want %q", tc.secret, tc.word, tc.mode, tc.length, got, err, tc.want)
		}
	}
}

func TestDeriveLegacyShape(t *testing.T) {
	for _, word := range []string{"a", "github", "x y z", strings.Repeat("w", 1000)} {
		got := Derive([]byte("s"), word)
		if len(got) != 24 || !strings.HasSuffix(got, "==") {
			t.Errorf("Derive(%q) = %q, want 24 chars ending in ==", word, got)
		}
	}
}

func TestDeriveDiffers(t *testing.T) {
	base := Derive([]byte("secret"), "word")
	if Derive([]byte("secret"), "word") != base {
		t.Error("same input gave different output")
	}
	if Derive([]byte("secret2"), "word") == base {
		t.Error("different secret gave the same output")
	}
	if Derive([]byte("secret"), "word2") == base {
		t.Error("different word gave the same output")
	}
}

func TestDeriveModeProperties(t *testing.T) {
	classes := map[string][]string{
		ModeAlnum:   {upperChars, lowerChars, digitChars},
		ModeSymbols: {upperChars, lowerChars, digitChars, symbolChars},
	}
	for mode, required := range classes {
		alphabet := strings.Join(required, "")
		for _, length := range []int{0, MinLength, 16, 33, MaxLength} {
			want := length
			if want == 0 {
				want = DefaultLength
			}
			// Many words, so the retry path for missing classes is exercised.
			for i := range 300 {
				word := strings.Repeat("w", i%7) + string(rune('a'+i%26)) + strings.Repeat("!", i/26)
				pw, err := DeriveMode([]byte("prop-secret"), word, mode, length)
				if err != nil {
					t.Fatalf("%s/%d/%q: %v", mode, length, word, err)
				}
				if len(pw) != want {
					t.Fatalf("%s/%d/%q: len %d, want %d", mode, length, word, len(pw), want)
				}
				if strings.Trim(pw, alphabet) != "" {
					t.Fatalf("%s/%d/%q: %q has characters outside the alphabet", mode, length, word, pw)
				}
				if !hasAllClasses(pw, required) {
					t.Fatalf("%s/%d/%q: %q is missing a required class", mode, length, word, pw)
				}
				again, _ := DeriveMode([]byte("prop-secret"), word, mode, length)
				if again != pw {
					t.Fatalf("%s/%d/%q: not deterministic", mode, length, word)
				}
			}
		}
	}
}

func TestDeriveModeIndependent(t *testing.T) {
	secret := []byte("s")
	a, _ := DeriveMode(secret, "github", ModeAlnum, 20)
	b, _ := DeriveMode(secret, "github", ModeAlnum, 21)
	c, _ := DeriveMode(secret, "github", ModeSymbols, 20)
	if strings.HasPrefix(b, a) {
		t.Errorf("length 21 output %q extends length 20 output %q", b, a)
	}
	if a == c {
		t.Error("alnum and symbols modes gave the same output")
	}
}

func TestDeriveModeErrors(t *testing.T) {
	for _, tc := range []struct {
		mode   string
		length int
	}{
		{ModeLegacy, 20},
		{"bogus", 0},
		{ModeAlnum, MinLength - 1},
		{ModeAlnum, MaxLength + 1},
		{ModeSymbols, -5},
	} {
		if _, err := DeriveMode([]byte("s"), "w", tc.mode, tc.length); err == nil {
			t.Errorf("DeriveMode(mode=%q, length=%d) succeeded, want error", tc.mode, tc.length)
		}
	}
}
