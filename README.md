# Oraxia - Deterministic Password Generator

Oraxia is a command-line password generator written in Go that creates secure, deterministic passwords based on a single input word. Oraxia ensures that the same input word always generates the same password, making it perfect for creating memorable yet strong passwords.

## Features

- **Deterministic Generation**: Same words always produce the same password
- **Secure Hashing**: Uses HMAC-SHA256 with a secret token for cryptographic strength
- **Command-Line Interface**: Simple to use from the terminal
- **Base64 Output**: Generates printable passwords with alphanumeric and special characters
- **Secure Secret Storage**: Saves the secret token in the OS keyring instead of a plaintext file

## How It Works

Oraxia takes your input word and computes an HMAC-SHA256 hash using your secret token. It uses the first 128 bits (16 bytes) of the hash, base64-encoded to create a strong, 22-character password.

## Installation

### Method 1: Build from source

1. Clone this repository:

   ```bash
   git clone https://github.com/madaghaxx/oraxia.git
   cd oraxia
   ```

2. Build the binary:

   ```bash
   go build -o oraxia main.go
   ```

3. (Optional) Install globally for command-line access:

   ```bash
   # Option 1: Move to system bin (requires sudo)
   sudo mv oraxia /usr/local/bin/

   # Option 2 (no sudo): Add to user bin (create ~/bin if it doesn't exist)
   mkdir -p ~/bin
   mv oraxia ~/bin/
   # Add ~/bin to PATH in your ~/.bashrc or ~/.zshrc: export PATH="$HOME/bin:$PATH"
   ```

4. Set your secret token the first time you run the app, or use the `-set` flag to enter it manually. This avoids storing the secret in an insecure plaintext file and reduces the chance of human error.

### Method 2: Use the ready-to-run binary

If you already have a compiled binary, use it directly without building.

1. Download or copy the release binary to a folder, for example:

   ```bash
   cp oraxia ~/bin/oraxia
   chmod +x ~/bin/oraxia
   ```

2. Make sure the binary is on your PATH or run it from its directory.

3. Set the secret if needed:

   ```bash
   ~/bin/oraxia -set
   ```

4. Run Oraxia:

   ```bash
   ~/bin/oraxia <word>
   ```

## Usage

After building and optionally installing the binary, use it from the command line:

```bash
# If not installed globally, run from the project directory
./oraxia <word>

# If installed globally, use anywhere
oraxia <word>
```

### Change the secret value

```bash
./oraxia -set
```

This prompts for the secret and saves it in the OS keyring. On the first run, Oraxia also prompts for the secret automatically if none is found.

### Examples

```bash
$ ./oraxia github
wzfJ26DDJZPlbMi6gzbJQA==

$ ./oraxia github
wzfJ26DDJZPlbMi6gzbJQA==
```

The same word always produces the same output when using the same stored secret.

## Secret Storage and Migration

Oraxia stores the secret in the OS keyring:

- Linux: GNOME Keyring / Secret Service
- macOS: Keychain
- Windows: Credential Manager

If a `secret.txt` file exists in the current directory, Oraxia will migrate it into the keyring automatically and remove the plaintext file.

## Security

Oraxia generates 22-character passwords with 128-bit entropy using HMAC-SHA256. The security relies on keeping your secret token private.

### Security Notes

- The secret token should be strong and kept private
- Do not keep the secret in plaintext files under version control
- Use `./oraxia -set` to change the secret when needed
- The deterministic password is useful for repeatable entry generation, but for critical accounts also consider using a dedicated password manager

## Requirements

- Go 1.16 or later

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Disclaimer

This tool is for educational and personal use. While it uses strong cryptography, the deterministic nature means it is not suitable for all security scenarios. Always use unique, strong passwords and consider a password manager for critical accounts.
