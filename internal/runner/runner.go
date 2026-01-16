package runner

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/feeniks01/ccam/internal/account"
	"github.com/feeniks01/ccam/internal/config"
)

// RateLimitPatterns are regex patterns that indicate a rate limit has been hit
var RateLimitPatterns = []string{
	`(?i)rate.?limit`,
	`(?i)usage.?limit`,
	`(?i)quota.?exceeded`,
	`(?i)too.?many.?requests`,
	`(?i)429`,
	`(?i)please.?try.?again.?later`,
	`(?i)limit.?reached`,
	`(?i)exceeded.*limit`,
}

// Runner manages Claude Code execution with auto-switching capability
type Runner struct {
	manager        *account.Manager
	currentAccount *config.Account
	accounts       []*config.Account
	accountIndex   int
	sessionID      string
	projectDir     string
	claudeArgs     []string
	cmd            *exec.Cmd
	mu             sync.Mutex
	switchFile     string
	patterns       []*regexp.Regexp
}

// NewRunner creates a new runner with the given accounts
func NewRunner(manager *account.Manager, accounts []*config.Account, startAccount *config.Account, projectDir string, claudeArgs []string) (*Runner, error) {
	if len(accounts) == 0 {
		return nil, fmt.Errorf("no accounts provided")
	}

	// Find the index of the starting account
	startIndex := 0
	for i, acc := range accounts {
		if acc.ID == startAccount.ID {
			startIndex = i
			break
		}
	}

	// Compile rate limit patterns
	patterns := make([]*regexp.Regexp, 0, len(RateLimitPatterns))
	for _, p := range RateLimitPatterns {
		re, err := regexp.Compile(p)
		if err == nil {
			patterns = append(patterns, re)
		}
	}

	// Get home directory for switch file
	home, _ := os.UserHomeDir()
	switchFile := filepath.Join(home, ".claude-accounts", "switch")

	return &Runner{
		manager:        manager,
		currentAccount: startAccount,
		accounts:       accounts,
		accountIndex:   startIndex,
		projectDir:     projectDir,
		claudeArgs:     claudeArgs,
		switchFile:     switchFile,
		patterns:       patterns,
	}, nil
}

// Run starts Claude Code and handles auto-switching
func (r *Runner) Run() error {
	// Clean up any existing switch file
	os.Remove(r.switchFile)

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start watching for manual switch trigger
	go r.watchSwitchFile()

	for {
		err := r.runOnce()
		if err != nil {
			// Check if this was a rate limit triggered switch
			if r.shouldSwitch() {
				if switchErr := r.switchAccount(); switchErr != nil {
					return fmt.Errorf("failed to switch accounts: %w", switchErr)
				}
				continue
			}
			return err
		}
		return nil
	}
}

// runOnce runs Claude Code once with the current account
func (r *Runner) runOnce() error {
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		return fmt.Errorf("'claude' command not found in PATH")
	}

	// Build arguments
	args := r.claudeArgs

	// If we have a session to resume, add the resume flag
	if r.sessionID != "" {
		args = append([]string{"--resume", r.sessionID}, args...)
	}

	// Create command
	r.cmd = exec.Command(claudePath, args...)
	r.cmd.Env = append(os.Environ(), fmt.Sprintf("CLAUDE_CONFIG_DIR=%s", r.currentAccount.ConfigPath))
	r.cmd.Dir = r.projectDir

	// Create pipes for output monitoring
	stdout, err := r.cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := r.cmd.StderrPipe()
	if err != nil {
		return err
	}

	// Connect stdin directly
	r.cmd.Stdin = os.Stdin

	// Start the command
	if err := r.cmd.Start(); err != nil {
		return err
	}

	// Monitor output in goroutines
	var wg sync.WaitGroup
	rateLimitDetected := make(chan bool, 1)

	wg.Add(2)
	go r.monitorOutput(stdout, os.Stdout, rateLimitDetected, &wg)
	go r.monitorOutput(stderr, os.Stderr, rateLimitDetected, &wg)

	// Wait for command to finish
	err = r.cmd.Wait()
	wg.Wait()

	// Check if we should switch due to rate limit
	select {
	case <-rateLimitDetected:
		r.setSwitch(true)
	default:
	}

	return err
}

func (r *Runner) monitorOutput(reader io.Reader, writer io.Writer, rateLimitChan chan<- bool, wg *sync.WaitGroup) {
	defer wg.Done()

	scanner := bufio.NewScanner(reader)
	// Increase buffer size for long lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// Write to output
		fmt.Fprintln(writer, line)

		// Check for session ID in output
		r.extractSessionID(line)

		// Check for rate limit patterns
		for _, pattern := range r.patterns {
			if pattern.MatchString(line) {
				select {
				case rateLimitChan <- true:
				default:
				}
				break
			}
		}
	}
}

func (r *Runner) extractSessionID(line string) {
	// Look for session ID patterns in output
	// Claude Code shows session ID in various formats
	patterns := []string{
		`session[:\s]+([a-f0-9-]{36})`,
		`Session ID[:\s]+([a-f0-9-]{36})`,
		`resuming[:\s]+([a-f0-9-]{36})`,
	}

	for _, p := range patterns {
		re := regexp.MustCompile(p)
		if matches := re.FindStringSubmatch(line); len(matches) > 1 {
			r.mu.Lock()
			r.sessionID = matches[1]
			r.mu.Unlock()
			return
		}
	}
}

var switchFlag bool
var switchMu sync.Mutex

func (r *Runner) shouldSwitch() bool {
	switchMu.Lock()
	defer switchMu.Unlock()
	return switchFlag
}

func (r *Runner) setSwitch(val bool) {
	switchMu.Lock()
	defer switchMu.Unlock()
	switchFlag = val
}

func (r *Runner) watchSwitchFile() {
	for {
		time.Sleep(500 * time.Millisecond)

		if _, err := os.Stat(r.switchFile); err == nil {
			// Switch file exists - trigger switch
			os.Remove(r.switchFile)
			r.setSwitch(true)

			// Gracefully terminate current Claude process
			if r.cmd != nil && r.cmd.Process != nil {
				r.cmd.Process.Signal(syscall.SIGINT)
			}
		}
	}
}

func (r *Runner) switchAccount() error {
	// Move to next account
	r.accountIndex = (r.accountIndex + 1) % len(r.accounts)
	newAccount := r.accounts[r.accountIndex]

	fmt.Printf("\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("  Switching from [%s] to [%s]\n", r.currentAccount.Alias, newAccount.Alias)
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	// Transfer session if we have one
	if r.sessionID != "" {
		if err := r.transferSession(newAccount); err != nil {
			fmt.Printf("  Warning: Could not transfer session: %v\n", err)
			fmt.Printf("  Starting fresh session...\n")
			r.sessionID = ""
		} else {
			fmt.Printf("  Session transferred successfully\n")
		}
	}

	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("\n")

	r.currentAccount = newAccount
	r.setSwitch(false)

	// Update last used
	_ = r.manager.UpdateLastUsed(newAccount.ID)

	return nil
}

func (r *Runner) transferSession(newAccount *config.Account) error {
	if r.sessionID == "" {
		return fmt.Errorf("no session to transfer")
	}

	// Construct project directory name (Claude uses dashes instead of slashes)
	projectName := strings.ReplaceAll(r.projectDir, "/", "-")
	if strings.HasPrefix(projectName, "-") {
		projectName = projectName[1:]
	}

	// Source session file
	srcSessionDir := filepath.Join(r.currentAccount.ConfigPath, "projects", projectName)
	srcSessionFile := filepath.Join(srcSessionDir, r.sessionID+".jsonl")

	// Destination
	dstSessionDir := filepath.Join(newAccount.ConfigPath, "projects", projectName)
	dstSessionFile := filepath.Join(dstSessionDir, r.sessionID+".jsonl")

	// Check if source exists
	if _, err := os.Stat(srcSessionFile); os.IsNotExist(err) {
		return fmt.Errorf("session file not found: %s", srcSessionFile)
	}

	// Create destination directory
	if err := os.MkdirAll(dstSessionDir, 0700); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Copy the session file
	srcData, err := os.ReadFile(srcSessionFile)
	if err != nil {
		return fmt.Errorf("failed to read session file: %w", err)
	}

	if err := os.WriteFile(dstSessionFile, srcData, 0600); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	// Also copy any associated files (like the session directory)
	srcSubDir := filepath.Join(srcSessionDir, r.sessionID)
	dstSubDir := filepath.Join(dstSessionDir, r.sessionID)
	if _, err := os.Stat(srcSubDir); err == nil {
		if err := copyDir(srcSubDir, dstSubDir); err != nil {
			// Non-fatal, just warn
			fmt.Printf("  Warning: Could not copy session subdirectory: %v\n", err)
		}
	}

	return nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(dstPath, data, info.Mode())
	})
}

// TriggerSwitch creates the switch file to trigger a manual switch
func TriggerSwitch() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	switchFile := filepath.Join(home, ".claude-accounts", "switch")

	// Create the switch file
	f, err := os.Create(switchFile)
	if err != nil {
		return err
	}
	return f.Close()
}
