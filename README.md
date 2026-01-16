# ccam - Claude Code Account Manager

Manage multiple Claude Code accounts and run them simultaneously with isolated configurations.

## The Problem

If you have both a personal and work Claude account, switching between them requires logging out and back in. This tool lets you run multiple accounts concurrently, each with isolated:

- Authentication credentials
- Conversation history
- Settings and configuration
- Project data

## Installation

### From Source

```bash
# Requires Go 1.21+
go install github.com/feeniks01/ccam@latest
```

### Manual Build

```bash
git clone https://github.com/feeniks01/ccam.git
cd ccam
go build -o ccam .
sudo mv ccam /usr/local/bin/
```

## Quick Start

```bash
# Add your accounts
ccam add --alias personal
ccam add --alias work

# Run Claude Code with each account (first run will prompt for authentication)
ccam run --account personal   # Terminal 1
ccam run --account work       # Terminal 2

# Set a default account
ccam default work

# Now just run without specifying
ccam run
```

## Auto-Switch on Rate Limit

When you hit usage limits on one account, automatically switch to another:

```bash
# Enable auto-switch mode
ccam run --auto-switch

# When rate limit is detected, ccam will:
# 1. Save your current session
# 2. Switch to the next account
# 3. Resume the session automatically

# Manual switch (run in another terminal)
ccam switch
```

**How it works:**
- Monitors Claude Code output for rate limit patterns
- Transfers your session to the next account
- Resumes with `--resume` to preserve context
- Brief interruption (~2 seconds) but conversation continues

## Commands

| Command | Description |
|---------|-------------|
| `ccam add --alias <name>` | Add a new account |
| `ccam list` | List all accounts |
| `ccam remove <account>` | Remove an account |
| `ccam run [--account <name>]` | Run Claude Code with account |
| `ccam run --auto-switch` | Run with automatic account switching |
| `ccam switch` | Manually trigger account switch |
| `ccam default <account>` | Set default account |
| `ccam which` | Show which account would be used |
| `ccam status [account]` | Show detailed account status |
| `ccam rename <old> <new>` | Rename an account |
| `ccam map <path> <account>` | Map directory to account |
| `ccam unmap <path>` | Remove directory mapping |
| `ccam mappings` | List all directory mappings |
| `ccam completion <shell>` | Generate shell completions |

## Directory Mappings

Automatically use specific accounts based on your current directory:

```bash
# Map directories to accounts
ccam map ~/work work
ccam map ~/personal personal

# Now when you're in ~/work/any-project
cd ~/work/my-project
ccam run  # Automatically uses 'work' account

# And in ~/personal/side-project
cd ~/personal/side-project
ccam run  # Automatically uses 'personal' account
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `CCAM_ACCOUNT` | Override account selection |
| `CCAM_AUTO_SWITCH=1` | Enable auto-switch mode |
| `CCAM_CONFIG_DIR` | Custom config directory (default: `~/.claude-accounts`) |

## Shell Completions

```bash
# Zsh (add to ~/.zshrc)
source <(ccam completion zsh)

# Bash
source <(ccam completion bash)

# Fish
ccam completion fish | source
```

## How It Works

`ccam` uses Claude Code's `CLAUDE_CONFIG_DIR` environment variable to point each account to an isolated configuration directory. When you run `ccam run --account work`, it:

1. Resolves which account to use (explicit flag > env var > directory mapping > default)
2. Sets `CLAUDE_CONFIG_DIR` to that account's isolated config path
3. Launches Claude Code with the isolated environment

Each account's data is stored in `~/.claude-accounts/accounts/<id>/.claude/`.

### Auto-Switch Architecture

When running with `--auto-switch`:

1. Claude Code runs as a subprocess (not exec)
2. Output is monitored for rate limit patterns
3. On detection (or manual `ccam switch`):
   - Current process receives SIGINT
   - Session file is copied to next account's config
   - New Claude Code starts with `--resume <session-id>`
4. Context is preserved across the switch

## Configuration

Global config is stored at `~/.claude-accounts/config.json`:

```json
{
  "default_account_id": "abc123",
  "directory_mappings": [
    {"path": "/Users/you/work", "account_id": "abc123"},
    {"path": "/Users/you/personal", "account_id": "def456"}
  ]
}
```

## License

MIT
