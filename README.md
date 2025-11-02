# kc - macOS Keychain Secret Manager

A lightweight CLI tool for securely managing secrets in macOS Keychain and resolving them in `.env` files at runtime.

## Features

- Store API keys and secrets securely in macOS Keychain
- Reference secrets in `.env` files using `kc://` protocol
- Resolve secrets at runtime when executing commands
- Simple, 1Password-style workflow for developers
- No cloud dependencies - everything stays local in your Keychain

## Installation

### Build from source

```bash
go build -o kc ./cmd/kc
sudo mv kc /usr/local/bin/
```

Or install to your Go bin directory:

```bash
go install ./cmd/kc
```

## Usage

### Add a Secret

Store a secret in macOS Keychain:

```bash
kc add DATABASE_PASSWORD mysecretpassword123
kc add API_KEY sk-abc123xyz789
```

### Get a Secret

Retrieve a secret from Keychain:

```bash
kc get DATABASE_PASSWORD
# Output: mysecretpassword123
```

### List Secrets

View all stored secret keys (values are not shown):

```bash
kc list
# Output:
# Found 2 secret(s):
#   - DATABASE_PASSWORD
#   - API_KEY
```

### Delete a Secret

Remove a secret from Keychain:

```bash
kc delete DATABASE_PASSWORD
```

### Run Commands with .env Resolution

Create a `.env` file with `kc://` references:

```bash
# .env
DATABASE_URL=postgres://user:kc://DATABASE_PASSWORD@localhost/mydb
API_KEY=kc://API_KEY
NODE_ENV=development
```

Run your application with resolved secrets:

```bash
kc run -- npm start
kc run -- docker-compose up
kc run -- python app.py
```

You can also specify a custom .env file:

```bash
kc run --env .env.production -- npm start
```

## How It Works

1. **Storage**: Secrets are stored as Generic Passwords in macOS Keychain under the service name "kc"
2. **Security**: Secrets are marked as non-synchronizable (won't sync to iCloud) and only accessible when device is unlocked
3. **Resolution**: When running commands, kc:
   - Loads your `.env` file
   - Finds all `kc://KEY_NAME` references
   - Replaces them with actual values from Keychain
   - Executes your command with the resolved environment variables

## Security Considerations

- **Keychain Prompts**: The first time kc accesses a secret, macOS may prompt you to allow access. Choose "Always Allow" for convenience.
- **Local Only**: Secrets are stored locally in your Keychain and are not synced to iCloud.
- **Access Control**: Secrets are only accessible when your device is unlocked.
- **Process Environment**: When running commands, secrets are exposed in the process environment (visible via certain `ps` flags). This is a limitation of environment variables in general.
- **Don't Commit**: Never commit `.env` files with real secrets to version control. Use `.env.example` with `kc://` placeholders instead.

## Examples

### Complete Workflow

```bash
# 1. Add your secrets to Keychain
kc add STRIPE_API_KEY sk_live_abc123
kc add DB_PASSWORD super_secret_pass

# 2. Create .env with references
cat > .env << EOF
STRIPE_API_KEY=kc://STRIPE_API_KEY
DATABASE_URL=postgres://user:kc://DB_PASSWORD@localhost/mydb
NODE_ENV=development
EOF

# 3. Run your application
kc run -- npm start

# 4. Your app receives fully resolved environment variables
```

### Multiple Environments

```bash
# Development
kc add DEV_API_KEY dev_key_123
echo "API_KEY=kc://DEV_API_KEY" > .env.development

# Production
kc add PROD_API_KEY prod_key_456
echo "API_KEY=kc://PROD_API_KEY" > .env.production

# Run with specific environment
kc run --env .env.production -- ./deploy.sh
```

## Reference Syntax

The `kc://` protocol supports alphanumeric characters, underscores, and dashes:

```bash
# Valid
API_KEY=kc://MY_SECRET
DB_PASS=kc://db-password-prod
TOKEN=kc://token123

# Invalid (unsupported characters)
SECRET=kc://my.secret     # dots not allowed
KEY=kc://my secret        # spaces not allowed
```

## Comparison with 1Password CLI

| Feature | kc | 1Password CLI |
|---------|-------|---------------|
| Storage | macOS Keychain | 1Password Vault |
| Cost | Free | Subscription required |
| Syntax | `kc://KEY` | `op://vault/item/field` |
| Scope | Local only | Cloud synced |
| Dependencies | None | 1Password account |

## Troubleshooting

### "Secret not found" Error

Make sure you've added the secret first:
```bash
kc add MY_SECRET my_value
```

### Keychain Access Prompts

If you're repeatedly prompted by macOS, click "Always Allow" instead of "Allow" when the prompt appears.

### .env File Not Found

By default, kc looks for `.env` in the current directory. Specify a custom path:
```bash
kc run --env /path/to/.env -- your-command
```

## Advanced: Using macOS Security Command

You can also manage kc secrets using the built-in macOS `security` command-line tool. This gives you low-level access to the same Keychain data.

### View Secret Metadata (without password)

```bash
security find-generic-password -s "kc" -a "SECRET_NAME"
```

Shows keychain location, creation date, modification date, and attributes.

### Get Secret Password Value

```bash
security find-generic-password -s "kc" -a "SECRET_NAME" -w
```

The `-w` flag outputs just the password (useful for scripts).

### List All kc Secrets

```bash
security dump-keychain 2>/dev/null | grep -B 2 -A 10 '"svce"<blob>="kc"'
```

Shows all keychain entries with service name "kc".

### Delete a Secret Manually

```bash
security delete-generic-password -s "kc" -a "SECRET_NAME"
```

Alternative to `kc delete`.

### Understanding the Output

Key information in `security` command output:
- **`svce`**: Service name (always "kc" for this tool)
- **`acct`**: Account name (your secret key name)
- **`cdat`**: Creation date
- **`mdat`**: Modification date
- **`class: "genp"`**: Generic password type
- **keychain path**: Usually `/Users/USERNAME/Library/Keychains/login.keychain-db`

### Equivalent Commands

```bash
# These are equivalent:
kc get MY_SECRET
security find-generic-password -s "kc" -a "MY_SECRET" -w

# These are equivalent:
kc delete MY_SECRET
security delete-generic-password -s "kc" -a "MY_SECRET"
```

## Development

### Project Structure

```
kc/
├── cmd/kc/          # CLI entry point
├── internal/
│   ├── keychain/       # Keychain operations
│   ├── dotenv/         # .env parsing and resolution
│   └── runner/         # Command execution
└── go.mod
```

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o kc ./cmd/kc
```

## License

MIT

## Contributing

Contributions welcome! Please open an issue or PR.
