# Oraxia - Deterministic Password Generator

[![CI](https://github.com/madaghaxx/oraxia/actions/workflows/ci.yml/badge.svg)](https://github.com/madaghaxx/oraxia/actions/workflows/ci.yml)

Oraxia is a command-line password generator written in Go. It creates secure, deterministic passwords from a single input word. The same word always generates the same password, so you get passwords that are easy to regenerate yet strong.

## Features

- **Deterministic Generation**: The same word always produces the same password
- **Secure Hashing**: Uses HMAC-SHA256 with a secret token for cryptographic strength
- **Command-Line Interface**: Simple to use from the terminal
- **Password Styles**: The classic base64 output, or letters+digits / letters+digits+symbols with a length you choose
- **Clipboard Support**: `--copy` puts the password on the clipboard instead of printing it
- **Secure Secret Storage**: Saves the secret token in the OS keyring instead of a plaintext file

## How It Works

Oraxia computes an HMAC-SHA256 hash of your input word, keyed with your secret token. By default it takes the first 128 bits (16 bytes) of the hash and base64-encodes them, giving a 24-character password (22 characters plus `==` padding).

## Installation

### Method 1: Download a release

Download the archive for your OS and CPU from the [Releases page](https://github.com/madaghaxx/oraxia/releases). Builds are available for Linux, macOS and Windows on amd64 and arm64. Extract it and put `oraxia` somewhere on your PATH:

```bash
tar -xzf oraxia_*_linux_amd64.tar.gz
mkdir -p ~/bin && mv oraxia ~/bin/
# Add ~/bin to PATH in your ~/.bashrc or ~/.zshrc: export PATH="$HOME/bin:$PATH"
```

You can verify the download against `checksums.txt` from the same release.

### Method 2: Install with Go

```bash
go install github.com/madaghaxx/oraxia@latest
```

This places the binary in `$(go env GOPATH)/bin`.

### Method 3: Build from source

```bash
git clone https://github.com/madaghaxx/oraxia.git
cd oraxia
go build -o oraxia .
```

Then optionally move it onto your PATH (`sudo mv oraxia /usr/local/bin/` or `mv oraxia ~/bin/`).

On the first run Oraxia asks for your secret token and stores it in the OS keyring. You can also set it at any time with `oraxia --set`.

## Usage

```bash
oraxia [flags] <word>
oraxia --set
```

| Flag | Description |
| --- | --- |
| `--mode legacy\|alnum\|symbols` | Password style (default `legacy`; see below) |
| `--length N` | Length for `alnum`/`symbols`, 12–64 (default 20) |
| `--copy` | Copy the password to the clipboard instead of printing it |
| `--set` | Set or change the stored secret, then exit |
| `--version` | Print the version |

Flags can go before or after the word. Only the password is written to stdout. Prompts and errors go to stderr, so `oraxia github | xclip` behaves as expected.

### Password modes

| Mode | Example output | Characters |
| --- | --- | --- |
| `legacy` (default) | `tGZV+/noEPbNtPv16Yd9aw==` | Base64, always 24 characters. This is the original Oraxia output and it never changes. |
| `alnum` | `nVnzx8hj6Vwjyafjtjn9` | `A-Z a-z 0-9`, always at least one of each |
| `symbols` | `!QYIC0uDlsaH+Z#i^m3%` | `A-Z a-z 0-9 !@#$%^&*-_=+`, always at least one of each |

`alnum` and `symbols` are useful for sites that reject `/` or `=` or that require a symbol. They are also deterministic, but they derive a separate password: `oraxia --mode alnum github` is unrelated to `oraxia github`. Different lengths give unrelated passwords too, so remember which mode and length you used for each site.

### Examples

```bash
$ oraxia github
wzfJ26DDJZPlbMi6gzbJQA==

$ oraxia github
wzfJ26DDJZPlbMi6gzbJQA==

$ oraxia --mode symbols --length 16 bank
...

$ oraxia --copy github
Password copied to clipboard.
```

The same word always produces the same output when using the same stored secret.

### Clipboard on Linux

`--copy` needs one of `xclip`, `xsel` (X11) or `wl-clipboard` (Wayland). Example: `sudo apt install xclip`.

## Secret Storage and Migration

Oraxia stores the secret in the OS keyring:

- Linux: GNOME Keyring / Secret Service
- macOS: Keychain
- Windows: Credential Manager

If a `secret.txt` file exists in the current directory and no secret is stored yet, Oraxia moves it into the keyring. The plaintext file is deleted only after the keyring write succeeds.

## Security

The default mode generates 24-character passwords carrying 128 bits of HMAC-SHA256 output. A 20-character `alnum` password carries about 119 bits, and a 20-character `symbols` password about 124 bits. The security relies on keeping your secret token private.

### Security Notes

- The secret token should be strong and kept private
- Do not keep the secret in plaintext files under version control
- Use `oraxia --set` to change the secret when needed. **Changing it changes every generated password.**
- Deterministic passwords make repeatable generation easy. For critical accounts, also consider a dedicated password manager.

## Development

Requires Go 1.26 or later.

```bash
go test -race ./...   # run tests
go vet ./...
gofmt -l .            # should print nothing
```

The tests include fixed "golden" outputs for every mode. If a change alters any password users already rely on, they fail. Never edit those vectors to make a test pass.

CI (`.github/workflows/ci.yml`) runs the following on every push and pull request:

- A format check, `go vet`, golangci-lint and govulncheck.
- The tests on Linux, macOS and Windows.

### Releasing

Push a version tag:

```bash
git tag v1.0.0
git push origin v1.0.0
```

The release workflow runs the tests. Then [GoReleaser](https://goreleaser.com) builds binaries for every OS and architecture and publishes them with checksums on the GitHub Releases page.

## Contributing

Contributions are welcome! Please make sure `go test ./...` passes and open a Pull Request.

## Disclaimer

This tool is for educational and personal use. While it uses strong cryptography, the deterministic nature means it is not suitable for all security scenarios. Always use unique, strong passwords and consider a password manager for critical accounts.
