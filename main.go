package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/feeniks01/ccam/internal/account"
	"github.com/feeniks01/ccam/internal/runner"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

// Color definitions
var (
	titleStyle   = color.New(color.FgCyan, color.Bold)
	successStyle = color.New(color.FgGreen)
	errorStyle   = color.New(color.FgRed)
	warnStyle    = color.New(color.FgYellow)
	dimStyle     = color.New(color.Faint)
	boldStyle    = color.New(color.Bold)
	accentStyle  = color.New(color.FgMagenta)
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "ccam",
	Short: "Claude Code Account Manager",
	Long: titleStyle.Sprint("ccam") + ` - Manage multiple Claude Code accounts

Run Claude Code with different accounts simultaneously.
Each account has isolated configuration, history, and credentials.`,
	Version: version,
}

func init() {
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(defaultCmd)
	rootCmd.AddCommand(whichCmd)
	rootCmd.AddCommand(mapCmd)
	rootCmd.AddCommand(unmapCmd)
	rootCmd.AddCommand(mappingsCmd)
	rootCmd.AddCommand(renameCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(completionCmd)
	rootCmd.AddCommand(switchCmd)
}

// ============================================================================
// ADD COMMAND
// ============================================================================

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new Claude Code account",
	Long: `Add a new Claude Code account with an alias.

The alias is used to reference the account in other commands.
On first use with 'ccam run', you'll be prompted to authenticate.`,
	Run: func(cmd *cobra.Command, args []string) {
		alias, _ := cmd.Flags().GetString("alias")

		if alias == "" {
			errorStyle.Println("Error: --alias is required")
			dimStyle.Println("Usage: ccam add --alias <name>")
			os.Exit(1)
		}

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		acc, err := mgr.AddAccount(alias)
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		successStyle.Printf("✓ Successfully added account: %s\n", acc.Alias)
		dimStyle.Printf("  Config directory: %s\n", acc.ConfigPath)

		if acc.IsDefault {
			accentStyle.Println("  (Set as default account)")
		}

		fmt.Println()
		fmt.Printf("Run '%s' to start Claude Code and authenticate.\n",
			boldStyle.Sprintf("ccam run --account %s", acc.Alias))
	},
}

func init() {
	addCmd.Flags().StringP("alias", "a", "", "Alias for the account (required)")
}

// ============================================================================
// LIST COMMAND
// ============================================================================

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configured accounts",
	Long:  `Display all configured Claude Code accounts with their status.`,
	Run: func(cmd *cobra.Command, args []string) {
		verbose, _ := cmd.Flags().GetBool("verbose")

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		accounts, err := mgr.ListAccounts()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		if len(accounts) == 0 {
			warnStyle.Println("No accounts configured.")
			dimStyle.Println("Run 'ccam add --alias <name>' to add your first account.")
			return
		}

		fmt.Println()
		titleStyle.Println("Claude Code Accounts")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println()

		// Header
		if verbose {
			fmt.Printf("  %-12s %-10s %-15s %-8s %s\n",
				dimStyle.Sprint("ALIAS"),
				dimStyle.Sprint("ID"),
				dimStyle.Sprint("LAST USED"),
				dimStyle.Sprint("STATUS"),
				dimStyle.Sprint("DEFAULT"))
			fmt.Println("  " + dimStyle.Sprint(strings.Repeat("─", 55)))
		} else {
			fmt.Printf("  %-12s %-15s %-8s %s\n",
				dimStyle.Sprint("ALIAS"),
				dimStyle.Sprint("LAST USED"),
				dimStyle.Sprint("STATUS"),
				dimStyle.Sprint("DEFAULT"))
			fmt.Println("  " + dimStyle.Sprint(strings.Repeat("─", 45)))
		}

		for _, acc := range accounts {
			defaultMark := ""
			if acc.IsDefault {
				defaultMark = accentStyle.Sprint("★")
			}

			lastUsed := formatTimeAgo(acc.LastUsedAt)
			status := getAccountStatus(acc)

			aliasStr := boldStyle.Sprint(acc.Alias)

			if verbose {
				fmt.Printf("  %-12s %-10s %-15s %-8s %s\n",
					aliasStr, dimStyle.Sprint(acc.ID[:8]), lastUsed, status, defaultMark)
			} else {
				fmt.Printf("  %-12s %-15s %-8s %s\n",
					aliasStr, lastUsed, status, defaultMark)
			}
		}

		fmt.Println()
		dimStyle.Println("  ★ = default account")
		fmt.Println()
	},
}

func init() {
	listCmd.Flags().BoolP("verbose", "v", false, "Show detailed information")
}

func getAccountStatus(acc *account.Account) string {
	// Check if the account has been authenticated by looking for credentials
	credPath := filepath.Join(acc.ConfigPath, ".credentials.json")
	if _, err := os.Stat(credPath); err == nil {
		return successStyle.Sprint("●")
	}

	// Check if settings.json exists (indicates some setup)
	settingsPath := filepath.Join(acc.ConfigPath, "settings.json")
	if _, err := os.Stat(settingsPath); err == nil {
		return warnStyle.Sprint("○")
	}

	return dimStyle.Sprint("○")
}

func formatTimeAgo(t time.Time) string {
	if t.IsZero() {
		return dimStyle.Sprint("never")
	}

	duration := time.Since(t)

	if duration < time.Minute {
		return "just now"
	} else if duration < time.Hour {
		mins := int(duration.Minutes())
		if mins == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", mins)
	} else if duration < 24*time.Hour {
		hours := int(duration.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else {
		days := int(duration.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// ============================================================================
// REMOVE COMMAND
// ============================================================================

var removeCmd = &cobra.Command{
	Use:   "remove <account>",
	Short: "Remove an account",
	Long: `Remove an account and its configuration.

This will delete all local configuration for the account,
including conversation history and settings.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		identifier := args[0]

		force, _ := cmd.Flags().GetBool("force")

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		// Get account to show what we're removing
		acc, err := mgr.GetAccount(identifier)
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		if !force {
			warnStyle.Printf("Are you sure you want to remove account '%s'?\n", acc.Alias)
			dimStyle.Printf("This will delete all configuration at: %s\n", acc.ConfigPath)
			fmt.Print("Type 'yes' to confirm: ")

			var response string
			fmt.Scanln(&response)
			if response != "yes" {
				dimStyle.Println("Cancelled.")
				return
			}
		}

		if err := mgr.RemoveAccount(identifier); err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		successStyle.Printf("✓ Removed account: %s\n", acc.Alias)
	},
}

func init() {
	removeCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")
}

// ============================================================================
// RUN COMMAND
// ============================================================================

var runCmd = &cobra.Command{
	Use:   "run [claude args...]",
	Short: "Run Claude Code with a specific account",
	Long: `Run Claude Code with the specified account's configuration.

If no account is specified, uses the default account or
directory mapping if configured.

Use --auto-switch to enable automatic account switching when rate limits are hit.
Use 'ccam switch' in another terminal to manually trigger a switch.

All additional arguments are passed to Claude Code.`,
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		// Handle --help ourselves since DisableFlagParsing is true
		for _, arg := range args {
			if arg == "--help" || arg == "-h" {
				fmt.Println(`Run Claude Code with a specific account

Usage:
  ccam run [flags] [-- claude args...]

Flags:
  -a, --account string   Account to use (alias or ID)
  -s, --auto-switch      Enable automatic account switching on rate limit
  -h, --help             Help for run

Environment Variables:
  CCAM_ACCOUNT           Override account selection
  CCAM_AUTO_SWITCH=1     Enable auto-switch mode

Examples:
  ccam run                          # Use default account
  ccam run --account work           # Use specific account
  ccam run --auto-switch            # Enable auto-switching between accounts
  ccam run -a work -s               # Both: specific account + auto-switch
  ccam run -- --model sonnet        # Pass flags to Claude Code`)
				return
			}
		}

		// Parse our own flags from args
		var accountFlag string
		var autoSwitch bool
		var claudeArgs []string

		for i := 0; i < len(args); i++ {
			arg := args[i]
			if arg == "--account" || arg == "-a" {
				if i+1 < len(args) {
					accountFlag = args[i+1]
					i++ // Skip the value
				}
			} else if strings.HasPrefix(arg, "--account=") {
				accountFlag = strings.TrimPrefix(arg, "--account=")
			} else if strings.HasPrefix(arg, "-a=") {
				accountFlag = strings.TrimPrefix(arg, "-a=")
			} else if arg == "--auto-switch" || arg == "-s" {
				autoSwitch = true
			} else if arg == "--" {
				// Everything after -- goes to Claude
				claudeArgs = append(claudeArgs, args[i+1:]...)
				break
			} else {
				claudeArgs = append(claudeArgs, arg)
			}
		}

		// Check environment variables
		if accountFlag == "" {
			accountFlag = os.Getenv("CCAM_ACCOUNT")
		}
		if os.Getenv("CCAM_AUTO_SWITCH") == "1" {
			autoSwitch = true
		}

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		// Get current directory for potential directory mapping
		currentDir, _ := os.Getwd()

		// Resolve which account to use
		acc, reason, err := mgr.ResolveAccount(accountFlag, currentDir)
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			fmt.Println()
			dimStyle.Println("Run 'ccam list' to see available accounts, or")
			dimStyle.Println("Run 'ccam add --alias <name>' to add a new account.")
			os.Exit(1)
		}

		// Update last used timestamp
		_ = mgr.UpdateLastUsed(acc.ID)

		// Print which account we're using
		accentStyle.Printf("[%s] ", acc.Alias)
		fmt.Printf("Starting Claude Code... ")
		dimStyle.Printf("(via %s)\n", reason)

		if autoSwitch {
			// Get all accounts for rotation
			accounts, err := mgr.ListAccounts()
			if err != nil {
				errorStyle.Printf("Error: %v\n", err)
				os.Exit(1)
			}

			if len(accounts) < 2 {
				warnStyle.Println("Warning: Auto-switch enabled but only one account configured.")
				dimStyle.Println("Add more accounts with 'ccam add --alias <name>' for auto-switching to work.")
			}

			dimStyle.Println("Auto-switch enabled. Use 'ccam switch' to manually trigger.")
			fmt.Println()

			// Use the runner for auto-switch mode
			r, err := runner.NewRunner(mgr, accounts, acc, currentDir, claudeArgs)
			if err != nil {
				errorStyle.Printf("Error: %v\n", err)
				os.Exit(1)
			}

			if err := r.Run(); err != nil {
				// Don't print error for normal exit
				if err.Error() != "exit status 0" && err.Error() != "signal: interrupt" {
					errorStyle.Printf("Error: %v\n", err)
					os.Exit(1)
				}
			}
		} else {
			// Simple mode: exec into claude directly
			claudePath, err := exec.LookPath("claude")
			if err != nil {
				errorStyle.Println("Error: 'claude' command not found in PATH")
				os.Exit(1)
			}

			// Set up environment with the account's config directory
			env := os.Environ()
			env = append(env, fmt.Sprintf("CLAUDE_CONFIG_DIR=%s", acc.ConfigPath))

			// Execute claude, replacing this process
			if err := syscall.Exec(claudePath, append([]string{"claude"}, claudeArgs...), env); err != nil {
				errorStyle.Printf("Error executing claude: %v\n", err)
				os.Exit(1)
			}
		}
	},
}

// ============================================================================
// DEFAULT COMMAND
// ============================================================================

var defaultCmd = &cobra.Command{
	Use:   "default <account>",
	Short: "Set the default account",
	Long:  `Set which account is used when no account is explicitly specified.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		identifier := args[0]

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		if err := mgr.SetDefault(identifier); err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		acc, _ := mgr.GetAccount(identifier)
		successStyle.Printf("✓ Default account set to: %s\n", acc.Alias)
	},
}

// ============================================================================
// WHICH COMMAND
// ============================================================================

var whichCmd = &cobra.Command{
	Use:   "which",
	Short: "Show which account would be used",
	Long:  `Show which account would be used in the current directory.`,
	Run: func(cmd *cobra.Command, args []string) {
		accountFlag, _ := cmd.Flags().GetString("account")

		// Check environment variable
		if accountFlag == "" {
			accountFlag = os.Getenv("CCAM_ACCOUNT")
		}

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		currentDir, _ := os.Getwd()

		acc, reason, err := mgr.ResolveAccount(accountFlag, currentDir)
		if err != nil {
			errorStyle.Printf("No account would be used: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Account: %s ", boldStyle.Sprint(acc.Alias))
		dimStyle.Printf("(via %s)\n", reason)
		dimStyle.Printf("Config:  %s\n", acc.ConfigPath)
	},
}

func init() {
	whichCmd.Flags().StringP("account", "a", "", "Explicit account to check")
}

// ============================================================================
// MAP COMMAND
// ============================================================================

var mapCmd = &cobra.Command{
	Use:   "map <path> <account>",
	Short: "Map a directory to an account",
	Long: `Map a directory path to an account for automatic selection.

When you run 'ccam run' from within the mapped directory (or its
subdirectories), the specified account will be used automatically.

Supports glob patterns like ~/work/* to match multiple directories.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]
		identifier := args[1]

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		if err := mgr.AddDirectoryMapping(path, identifier); err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		acc, _ := mgr.GetAccount(identifier)
		successStyle.Printf("✓ Mapped %s → %s\n", path, acc.Alias)
	},
}

// ============================================================================
// UNMAP COMMAND
// ============================================================================

var unmapCmd = &cobra.Command{
	Use:   "unmap <path>",
	Short: "Remove a directory mapping",
	Long:  `Remove a directory to account mapping.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		if err := mgr.RemoveDirectoryMapping(path); err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		successStyle.Printf("✓ Removed mapping for: %s\n", path)
	},
}

// ============================================================================
// MAPPINGS COMMAND
// ============================================================================

var mappingsCmd = &cobra.Command{
	Use:   "mappings",
	Short: "List all directory mappings",
	Long:  `Display all directory to account mappings.`,
	Run: func(cmd *cobra.Command, args []string) {
		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		mappings, err := mgr.GetDirectoryMappings()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		if len(mappings) == 0 {
			warnStyle.Println("No directory mappings configured.")
			dimStyle.Println("Use 'ccam map <path> <account>' to add a mapping.")
			return
		}

		fmt.Println()
		titleStyle.Println("Directory Mappings")
		fmt.Println(strings.Repeat("─", 50))
		fmt.Println()

		for _, m := range mappings {
			fmt.Printf("  %s → %s\n", m.Path, boldStyle.Sprint(m.Account.Alias))
		}

		fmt.Println()
	},
}

// ============================================================================
// RENAME COMMAND
// ============================================================================

var renameCmd = &cobra.Command{
	Use:   "rename <old-alias> <new-alias>",
	Short: "Rename an account alias",
	Long:  `Change the alias of an existing account.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		oldAlias := args[0]
		newAlias := args[1]

		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		// Get existing account
		acc, err := mgr.GetAccount(oldAlias)
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		// Check if new alias is taken
		existing, _ := mgr.GetAccount(newAlias)
		if existing != nil {
			errorStyle.Printf("Error: alias '%s' is already in use\n", newAlias)
			os.Exit(1)
		}

		// Update and save
		acc.Alias = newAlias
		if err := mgr.Storage().SaveAccount(acc); err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		successStyle.Printf("✓ Renamed account: %s → %s\n", oldAlias, newAlias)
	},
}

// ============================================================================
// STATUS COMMAND
// ============================================================================

var statusCmd = &cobra.Command{
	Use:   "status [account]",
	Short: "Show detailed status of an account",
	Long:  `Display detailed information about an account including config paths and authentication status.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		mgr, err := account.NewManager()
		if err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		var acc *account.Account

		if len(args) > 0 {
			acc, err = mgr.GetAccount(args[0])
			if err != nil {
				errorStyle.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		} else {
			// Use default or resolved account
			currentDir, _ := os.Getwd()
			acc, _, err = mgr.ResolveAccount("", currentDir)
			if err != nil {
				errorStyle.Printf("Error: %v\n", err)
				dimStyle.Println("Specify an account or set a default.")
				os.Exit(1)
			}
		}

		fmt.Println()
		titleStyle.Printf("Account: %s\n", acc.Alias)
		fmt.Println(strings.Repeat("─", 40))
		fmt.Println()

		// Basic info
		fmt.Printf("  %-14s %s\n", dimStyle.Sprint("ID:"), acc.ID)
		fmt.Printf("  %-14s %s\n", dimStyle.Sprint("Alias:"), boldStyle.Sprint(acc.Alias))

		if acc.IsDefault {
			fmt.Printf("  %-14s %s\n", dimStyle.Sprint("Default:"), successStyle.Sprint("Yes"))
		} else {
			fmt.Printf("  %-14s %s\n", dimStyle.Sprint("Default:"), "No")
		}

		fmt.Println()

		// Timestamps
		fmt.Printf("  %-14s %s\n", dimStyle.Sprint("Created:"), acc.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("  %-14s %s\n", dimStyle.Sprint("Last used:"), formatTimeAgo(acc.LastUsedAt))

		fmt.Println()

		// Paths
		fmt.Printf("  %-14s %s\n", dimStyle.Sprint("Config path:"), acc.ConfigPath)

		// Check what exists in the config directory
		fmt.Println()
		dimStyle.Println("  Config status:")

		checkFile := func(name, path string) {
			if _, err := os.Stat(path); err == nil {
				fmt.Printf("    %s %s\n", successStyle.Sprint("●"), name)
			} else {
				fmt.Printf("    %s %s\n", dimStyle.Sprint("○"), dimStyle.Sprint(name))
			}
		}

		checkFile("settings.json", filepath.Join(acc.ConfigPath, "settings.json"))
		checkFile("history.jsonl", filepath.Join(acc.ConfigPath, "history.jsonl"))
		checkFile("projects/", filepath.Join(acc.ConfigPath, "projects"))

		fmt.Println()
	},
}

// ============================================================================
// COMPLETION COMMAND
// ============================================================================

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for ccam.

To load completions:

Bash:
  $ source <(ccam completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ ccam completion bash > /etc/bash_completion.d/ccam
  # macOS:
  $ ccam completion bash > $(brew --prefix)/etc/bash_completion.d/ccam

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ ccam completion zsh > "${fpath[1]}/_ccam"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ ccam completion fish | source

  # To load completions for each session, execute once:
  $ ccam completion fish > ~/.config/fish/completions/ccam.fish

PowerShell:
  PS> ccam completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> ccam completion powershell > ccam.ps1
  # and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
	},
}

// ============================================================================
// SWITCH COMMAND
// ============================================================================

var switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Trigger account switch in running session",
	Long: `Manually trigger an account switch in a running 'ccam run --auto-switch' session.

Run this command in a separate terminal while Claude Code is running
with auto-switch enabled. The running session will:
1. Gracefully exit current Claude Code
2. Transfer the session to the next account
3. Resume with the new account

Example:
  # Terminal 1
  ccam run --auto-switch

  # Terminal 2 (when you want to switch)
  ccam switch`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runner.TriggerSwitch(); err != nil {
			errorStyle.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		successStyle.Println("Switch triggered!")
		dimStyle.Println("The running session will switch to the next account.")
	},
}
