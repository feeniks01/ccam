# Product Requirements Document: Claude Code Multi-Account Manager

## Overview

**Product Name:** Claude Code Account Manager (working title: `claude-accounts` or `ccam`)

**Problem Statement:** Users who have multiple Claude accounts (e.g., work and personal) cannot easily run multiple instances of Claude Code simultaneously. Currently, Claude Code uses a single authentication context, requiring users to manually log out and log back in when switching between accounts. This creates friction for users who need to:
- Keep work and personal coding projects separate
- Bill different projects to different accounts/organizations
- Maintain separate conversation histories and contexts
- Comply with organizational policies that require work-related AI usage on company accounts

**Target Users:**
- Software engineers with both personal and work Claude subscriptions
- Contractors working across multiple organizations
- Developers who want to separate hobby projects from professional work
- Teams with shared organizational accounts alongside personal accounts

---

## Goals & Success Metrics

### Goals
1. Enable seamless concurrent usage of multiple Claude accounts
2. Provide clear visual and contextual separation between accounts
3. Maintain security and prevent accidental cross-account data leakage
4. Integrate naturally with existing Claude Code workflows

### Success Metrics
- Users can switch between accounts in < 2 seconds
- Zero incidents of accidental cross-account authentication
- Support for N accounts without performance degradation
- CLI startup time overhead < 500ms compared to vanilla Claude Code

---

## User Stories

### Core User Stories

1. **As a developer with work and personal accounts**, I want to run Claude Code in two terminal windows simultaneously, each authenticated to a different account, so that I can work on both work and personal projects without logging in/out.

2. **As a contractor**, I want to quickly switch which account is active in my current terminal session, so that I can bill the correct organization for my AI usage.

3. **As a user**, I want to see which account is currently active at all times, so that I never accidentally use the wrong account for a project.

4. **As a security-conscious user**, I want my authentication tokens stored securely and isolated per account, so that compromising one account doesn't affect others.

5. **As a team lead**, I want to set a default account for specific directories/projects, so that team members automatically use the correct organizational account when working in those directories.

### Secondary User Stories

6. **As a user**, I want to add a new account without disrupting my current session, so that I can onboard new accounts seamlessly.

7. **As a user**, I want to remove/revoke an account and its stored credentials, so that I can maintain good security hygiene.

8. **As a user**, I want to see a list of all configured accounts and their status (authenticated, expired, etc.), so that I can manage my accounts effectively.

9. **As a user**, I want to alias my accounts with friendly names (e.g., "work", "personal", "client-acme"), so that I can reference them easily without remembering email addresses.

---

## Functional Requirements

### FR1: Account Management

| ID | Requirement | Priority |
|----|-------------|----------|
| FR1.1 | Add new Claude account via OAuth flow | P0 |
| FR1.2 | Remove/revoke existing account | P0 |
| FR1.3 | List all configured accounts with status | P0 |
| FR1.4 | Assign custom aliases to accounts | P1 |
| FR1.5 | Set a global default account | P1 |
| FR1.6 | Refresh expired authentication tokens | P0 |
| FR1.7 | Display account metadata (email, org, plan type) | P2 |

### FR2: Account Switching & Selection

| ID | Requirement | Priority |
|----|-------------|----------|
| FR2.1 | Start Claude Code with a specific account via flag (e.g., `--account work`) | P0 |
| FR2.2 | Switch accounts within an active session | P1 |
| FR2.3 | Directory-based automatic account selection | P1 |
| FR2.4 | Environment variable override for account selection | P1 |
| FR2.5 | Interactive account picker when multiple accounts exist and none specified | P2 |

### FR3: Visual Indicators & UX

| ID | Requirement | Priority |
|----|-------------|----------|
| FR3.1 | Display active account in CLI prompt/status bar | P0 |
| FR3.2 | Color-coding per account (user-configurable) | P2 |
| FR3.3 | Warning when switching accounts mid-conversation | P1 |
| FR3.4 | Confirmation prompt before actions that could leak data across accounts | P1 |

### FR4: Isolation & Security

| ID | Requirement | Priority |
|----|-------------|----------|
| FR4.1 | Isolated credential storage per account | P0 |
| FR4.2 | Isolated conversation history per account | P0 |
| FR4.3 | Isolated configuration/settings per account (optional) | P2 |
| FR4.4 | Secure storage using OS keychain/credential manager | P0 |
| FR4.5 | No cross-account data in shared memory during concurrent sessions | P0 |

### FR5: Concurrent Session Support

| ID | Requirement | Priority |
|----|-------------|----------|
| FR5.1 | Multiple terminal sessions can run different accounts simultaneously | P0 |
| FR5.2 | Lock-free operation (no blocking between sessions) | P0 |
| FR5.3 | Graceful handling of token refresh across concurrent sessions | P1 |

---

## Non-Functional Requirements

### NFR1: Performance
- Account switching should complete in < 2 seconds
- CLI startup overhead should be < 500ms compared to single-account mode
- Memory overhead per additional account context should be < 10MB

### NFR2: Security
- Credentials must be stored using OS-native secure storage (macOS Keychain, Windows Credential Manager, Linux Secret Service)
- No credentials should be written to plain-text files
- Tokens should never be logged or exposed in error messages
- Support for credential encryption at rest

### NFR3: Compatibility
- Must work on macOS, Windows, and Linux
- Must be compatible with existing Claude Code versions (wrapper approach) or integrate cleanly
- Should support both interactive and non-interactive (CI/CD) usage patterns

### NFR4: Reliability
- Graceful degradation if secure storage is unavailable
- Clear error messages for authentication failures
- Automatic retry with exponential backoff for transient failures

---

## Technical Architecture Considerations

### Approach Options

**Option A: Wrapper CLI**
- Standalone tool that wraps the official Claude Code CLI
- Manages credentials and injects appropriate auth context
- Pros: No dependency on Claude Code internals, easier to maintain
- Cons: May break with Claude Code updates, limited integration depth

**Option B: Claude Code Plugin/Extension**
- If Claude Code supports a plugin architecture, build as an official extension
- Pros: Deep integration, official support potential
- Cons: Depends on extension API availability

**Option C: Configuration Profile Manager**
- Manages separate Claude Code configuration directories per account
- Sets appropriate environment variables before launching Claude Code
- Pros: Simple, leverages existing Claude Code behavior
- Cons: May require more disk space, potential config drift

### Recommended Approach
Option C (Configuration Profile Manager) is recommended for initial implementation due to:
- Minimal coupling to Claude Code internals
- Leverages existing single-account functionality
- Clear separation of concerns
- Easier to maintain across Claude Code updates

### Data Model

```
Account {
  id: UUID
  alias: string (e.g., "work", "personal")
  email: string
  organizationId: string (optional)
  organizationName: string (optional)
  planType: string (e.g., "pro", "team", "enterprise")
  configPath: string (path to isolated config directory)
  createdAt: timestamp
  lastUsedAt: timestamp
  isDefault: boolean
}

DirectoryMapping {
  path: string (glob pattern supported)
  accountId: UUID
}

GlobalConfig {
  defaultAccountId: UUID (optional)
  directoryMappings: DirectoryMapping[]
  showAccountInPrompt: boolean
  accountColors: Map<UUID, string>
}
```

### File Structure

```
~/.claude-accounts/
├── config.json                 # Global configuration
├── accounts/
│   ├── {account-id-1}/
│   │   ├── .claude/           # Isolated Claude Code config
│   │   └── metadata.json      # Account metadata
│   └── {account-id-2}/
│       ├── .claude/
│       └── metadata.json
└── credentials/                # Managed by OS keychain, not stored here
```

---

## CLI Interface Design

### Commands

```bash
# Account Management
ccam add                        # Start OAuth flow to add new account
ccam add --alias work           # Add account with alias
ccam remove <account>           # Remove account (by alias or email)
ccam list                       # List all accounts with status
ccam list --verbose             # Include detailed metadata
ccam rename <old> <new>         # Rename account alias
ccam default <account>          # Set default account
ccam refresh <account>          # Force token refresh

# Running Claude Code
ccam run                        # Run with default account
ccam run --account work         # Run with specific account
ccam run --account personal     # Run with different account
ccam run -a work                # Short flag

# Directory Mapping
ccam map <path> <account>       # Map directory to account
ccam unmap <path>               # Remove directory mapping
ccam mappings                   # List all directory mappings

# Session Management
ccam status                     # Show current session info
ccam which                      # Show which account would be used in current directory

# Configuration
ccam config set <key> <value>   # Set configuration option
ccam config get <key>           # Get configuration value
ccam config list                # List all configuration
```

### Environment Variables

```bash
CCAM_ACCOUNT=work              # Override account selection
CCAM_CONFIG_DIR=~/.claude-accounts  # Custom config location
CCAM_NO_DIRECTORY_MAPPING=1    # Disable automatic directory mapping
```

### Example Usage Flows

```bash
# Initial setup
$ ccam add --alias personal
Opening browser for authentication...
Successfully added account: personal (evan@personal.com)

$ ccam add --alias work
Opening browser for authentication...
Successfully added account: work (evan@company.com)

$ ccam default work
Default account set to: work

# Daily usage
$ ccam list
  ALIAS      EMAIL                ORG          STATUS      LAST USED
* work       evan@company.com     Acme Corp    Active      2 hours ago
  personal   evan@personal.com    -            Active      1 day ago

# In work project directory
$ cd ~/work/project-alpha
$ ccam run
[work] Starting Claude Code...

# In personal project directory (different terminal)
$ cd ~/personal/side-project
$ ccam run --account personal
[personal] Starting Claude Code...

# Directory mapping
$ ccam map ~/work/* work
Mapped ~/work/* to account: work

$ cd ~/work/any-project
$ ccam which
Account: work (via directory mapping: ~/work/*)
```

---

## User Interface Mockups

### Account Status Display

```
┌─────────────────────────────────────────────────────────────────┐
│  Claude Code [work: evan@company.com]                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  > How can I help you today?                                   │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Account Switcher (Interactive)

```
? Select an account to use:
  ● work (evan@company.com) - Acme Corp [DEFAULT]
  ○ personal (evan@personal.com)
  ○ client-beta (evan@beta-consulting.com) - Beta Inc

  [↑↓ to move, enter to select, q to quit]
```

### Account List Output

```
$ ccam list

Claude Code Accounts
════════════════════════════════════════════════════════════════

  ALIAS        EMAIL                    ORGANIZATION     STATUS
  ─────────────────────────────────────────────────────────────
* work         evan@company.com         Acme Corp        ● Active
  personal     evan@personal.com        -                ● Active
  client       evan@consulting.com      Beta Inc         ○ Expired

* = default account
● = authenticated  ○ = needs re-authentication

Run 'ccam refresh <account>' to re-authenticate expired accounts.
```

---

## Edge Cases & Error Handling

### Edge Cases

| Scenario | Behavior |
|----------|----------|
| No accounts configured | Prompt to add first account |
| Default account token expired | Prompt for re-authentication before proceeding |
| Directory mapped to removed account | Warn and fall back to default |
| Two accounts with same email (different orgs) | Require unique aliases, show org in disambiguation |
| Concurrent token refresh | Use file locking to prevent race conditions |
| Account removed while session active | Allow session to complete, warn on next command |

### Error Messages

```bash
# No accounts
Error: No accounts configured.
Run 'ccam add' to add your first account.

# Account not found
Error: Account 'unknown' not found.
Available accounts: work, personal
Run 'ccam list' to see all accounts.

# Authentication expired
Error: Authentication expired for account 'work'.
Run 'ccam refresh work' to re-authenticate.

# Secure storage unavailable
Warning: Secure credential storage unavailable.
Credentials will be stored with filesystem encryption.
For better security, install [platform-specific instructions].
```

---

## Security Considerations

### Threat Model

| Threat | Mitigation |
|--------|------------|
| Credential theft from disk | Use OS keychain, never store plaintext |
| Cross-account data leakage | Isolated config directories, process separation |
| Token interception | HTTPS only, no logging of tokens |
| Malicious directory mapping | Validate paths, warn on suspicious mappings |
| Concurrent access race conditions | File locking for shared resources |

### Security Best Practices
1. Credentials stored exclusively in OS secure storage
2. Configuration files contain no secrets
3. Audit log of account switches (optional, opt-in)
4. Session tokens scoped to minimum required permissions
5. Clear credential cleanup on account removal

---

## Future Considerations (Out of Scope for V1)

- **Team account management**: Shared organizational account pools
- **Usage analytics**: Track usage across accounts for billing visibility
- **Account groups**: Logical grouping of accounts for batch operations
- **Sync across machines**: Cloud sync of account configuration (not credentials)
- **IDE integration**: VS Code / JetBrains extensions for visual account switching
- **MCP server awareness**: Per-account MCP server configurations
- **Conversation transfer**: Move conversations between accounts (with consent)

---

## Open Questions

1. **How does Claude Code currently store authentication?** Need to verify the exact mechanism to ensure compatibility.

2. **Is there an official Claude Code API for authentication management?** Would enable deeper integration than wrapper approach.

3. **Should conversation history be truly isolated or optionally shared?** Some users might want to continue a conversation under a different account.

4. **What's the token refresh mechanism?** Need to understand OAuth flow details for proper refresh handling.

5. **Are there rate limits per-account that need to be surfaced?** Users might want visibility into rate limit status per account.

---

## Appendix

### Competitive Analysis

| Tool | Multi-Account Support | Notes |
|------|----------------------|-------|
| AWS CLI | Named profiles in ~/.aws/credentials | Gold standard for multi-account CLI |
| gcloud | `gcloud config configurations` | Project-based switching |
| GitHub CLI | `gh auth switch` | Recent addition, account-based |
| kubectl | Contexts in kubeconfig | Cluster + namespace + user |

### References
- Claude Code documentation
- OAuth 2.0 best practices for CLI applications
- OS keychain integration patterns (macOS Keychain, Windows DPAPI, libsecret)
