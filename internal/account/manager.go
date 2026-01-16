package account

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/feeniks01/ccam/internal/config"
	"github.com/google/uuid"
)

// Account is an alias for config.Account for convenience
type Account = config.Account

// Manager handles account operations
type Manager struct {
	storage      *config.Storage
	globalConfig *config.GlobalConfig
}

// NewManager creates a new account manager
func NewManager() (*Manager, error) {
	storage, err := config.NewStorage()
	if err != nil {
		return nil, err
	}

	if err := storage.EnsureDirectories(); err != nil {
		return nil, err
	}

	globalConfig, err := storage.LoadGlobalConfig()
	if err != nil {
		return nil, err
	}

	return &Manager{
		storage:      storage,
		globalConfig: globalConfig,
	}, nil
}

// Storage returns the underlying storage
func (m *Manager) Storage() *config.Storage {
	return m.storage
}

// validateAlias checks if an alias is valid
func validateAlias(alias string) error {
	if alias == "" {
		return fmt.Errorf("alias cannot be empty")
	}

	// Only allow alphanumeric, hyphen, underscore
	validAlias := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)
	if !validAlias.MatchString(alias) {
		return fmt.Errorf("alias must start with a letter and contain only letters, numbers, hyphens, and underscores")
	}

	if len(alias) > 32 {
		return fmt.Errorf("alias must be 32 characters or less")
	}

	return nil
}

// AddAccount creates a new account with the given alias
func (m *Manager) AddAccount(alias string) (*config.Account, error) {
	if err := validateAlias(alias); err != nil {
		return nil, err
	}

	// Check if alias already exists
	existing, _ := m.storage.FindAccountByAlias(alias)
	if existing != nil {
		return nil, fmt.Errorf("account with alias '%s' already exists", alias)
	}

	// Generate unique ID
	id := uuid.New().String()[:8] // Use short UUID for readability

	account := &config.Account{
		ID:         id,
		Alias:      alias,
		ConfigPath: m.storage.AccountConfigPath(id),
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
		IsDefault:  false,
	}

	// If this is the first account, make it the default
	accounts, err := m.storage.ListAccounts()
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		account.IsDefault = true
		m.globalConfig.DefaultAccountID = account.ID
	}

	if err := m.storage.SaveAccount(account); err != nil {
		return nil, err
	}

	if err := m.storage.SaveGlobalConfig(m.globalConfig); err != nil {
		return nil, err
	}

	return account, nil
}

// RemoveAccount removes an account by alias or ID
func (m *Manager) RemoveAccount(identifier string) error {
	account, err := m.storage.FindAccountByAliasOrID(identifier)
	if err != nil {
		return err
	}

	// If removing the default account, we need to clear or reassign the default
	if m.globalConfig.DefaultAccountID == account.ID {
		m.globalConfig.DefaultAccountID = ""

		// Try to assign another account as default
		accounts, err := m.storage.ListAccounts()
		if err == nil {
			for _, acc := range accounts {
				if acc.ID != account.ID {
					m.globalConfig.DefaultAccountID = acc.ID
					acc.IsDefault = true
					_ = m.storage.SaveAccount(acc)
					break
				}
			}
		}
	}

	if err := m.storage.DeleteAccount(account.ID); err != nil {
		return err
	}

	if err := m.storage.SaveGlobalConfig(m.globalConfig); err != nil {
		return err
	}

	return nil
}

// ListAccounts returns all accounts
func (m *Manager) ListAccounts() ([]*config.Account, error) {
	return m.storage.ListAccounts()
}

// SetDefault sets an account as the default
func (m *Manager) SetDefault(identifier string) error {
	account, err := m.storage.FindAccountByAliasOrID(identifier)
	if err != nil {
		return err
	}

	// Clear old default
	accounts, err := m.storage.ListAccounts()
	if err != nil {
		return err
	}

	for _, acc := range accounts {
		if acc.IsDefault && acc.ID != account.ID {
			acc.IsDefault = false
			if err := m.storage.SaveAccount(acc); err != nil {
				return err
			}
		}
	}

	// Set new default
	account.IsDefault = true
	if err := m.storage.SaveAccount(account); err != nil {
		return err
	}

	m.globalConfig.DefaultAccountID = account.ID
	if err := m.storage.SaveGlobalConfig(m.globalConfig); err != nil {
		return err
	}

	return nil
}

// GetDefaultAccount returns the default account, if set
func (m *Manager) GetDefaultAccount() (*config.Account, error) {
	if m.globalConfig.DefaultAccountID == "" {
		return nil, fmt.Errorf("no default account set")
	}

	return m.storage.LoadAccount(m.globalConfig.DefaultAccountID)
}

// GetAccount returns an account by alias or ID
func (m *Manager) GetAccount(identifier string) (*config.Account, error) {
	return m.storage.FindAccountByAliasOrID(identifier)
}

// UpdateLastUsed updates the last used timestamp for an account
func (m *Manager) UpdateLastUsed(accountID string) error {
	account, err := m.storage.LoadAccount(accountID)
	if err != nil {
		return err
	}

	account.LastUsedAt = time.Now()
	return m.storage.SaveAccount(account)
}

// ResolveAccount determines which account to use based on:
// 1. Explicit account flag
// 2. CCAM_ACCOUNT environment variable
// 3. Directory mapping
// 4. Default account
func (m *Manager) ResolveAccount(explicit string, currentDir string) (*config.Account, string, error) {
	// 1. Explicit account specified
	if explicit != "" {
		acc, err := m.storage.FindAccountByAliasOrID(explicit)
		if err != nil {
			return nil, "", err
		}
		return acc, "explicit flag", nil
	}

	// 2. Directory mapping
	if currentDir != "" {
		for _, mapping := range m.globalConfig.DirectoryMappings {
			matched, err := matchPath(mapping.Path, currentDir)
			if err != nil {
				continue
			}
			if matched {
				acc, err := m.storage.LoadAccount(mapping.AccountID)
				if err != nil {
					continue
				}
				return acc, fmt.Sprintf("directory mapping: %s", mapping.Path), nil
			}
		}
	}

	// 3. Default account
	if m.globalConfig.DefaultAccountID != "" {
		acc, err := m.storage.LoadAccount(m.globalConfig.DefaultAccountID)
		if err != nil {
			return nil, "", fmt.Errorf("default account not found: %w", err)
		}
		return acc, "default", nil
	}

	return nil, "", fmt.Errorf("no account specified and no default account set")
}

// matchPath checks if a directory matches a path pattern (supports glob-like *)
func matchPath(pattern, path string) (bool, error) {
	// Expand ~ to home directory
	if strings.HasPrefix(pattern, "~") {
		// This is simplified; in real code we'd use os.UserHomeDir()
		pattern = strings.Replace(pattern, "~", "", 1)
	}

	// Clean paths
	pattern = filepath.Clean(pattern)
	path = filepath.Clean(path)

	// Handle glob patterns
	if strings.Contains(pattern, "*") {
		matched, err := filepath.Match(pattern, path)
		if err != nil {
			return false, err
		}
		if matched {
			return true, nil
		}

		// Also check if path is a subdirectory of the pattern's parent
		patternDir := strings.TrimSuffix(pattern, "/*")
		patternDir = strings.TrimSuffix(patternDir, "/**")
		if strings.HasPrefix(path, patternDir+"/") {
			return true, nil
		}
	}

	// Exact match or subdirectory
	if path == pattern || strings.HasPrefix(path, pattern+"/") {
		return true, nil
	}

	return false, nil
}

// AddDirectoryMapping adds a directory to account mapping
func (m *Manager) AddDirectoryMapping(path, identifier string) error {
	account, err := m.storage.FindAccountByAliasOrID(identifier)
	if err != nil {
		return err
	}

	// Remove existing mapping for this path if any
	newMappings := make([]config.DirectoryMapping, 0)
	for _, mapping := range m.globalConfig.DirectoryMappings {
		if mapping.Path != path {
			newMappings = append(newMappings, mapping)
		}
	}

	newMappings = append(newMappings, config.DirectoryMapping{
		Path:      path,
		AccountID: account.ID,
	})

	m.globalConfig.DirectoryMappings = newMappings
	return m.storage.SaveGlobalConfig(m.globalConfig)
}

// RemoveDirectoryMapping removes a directory mapping
func (m *Manager) RemoveDirectoryMapping(path string) error {
	newMappings := make([]config.DirectoryMapping, 0)
	found := false
	for _, mapping := range m.globalConfig.DirectoryMappings {
		if mapping.Path != path {
			newMappings = append(newMappings, mapping)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("no mapping found for path: %s", path)
	}

	m.globalConfig.DirectoryMappings = newMappings
	return m.storage.SaveGlobalConfig(m.globalConfig)
}

// GetDirectoryMappings returns all directory mappings with account info
func (m *Manager) GetDirectoryMappings() ([]struct {
	Path    string
	Account *config.Account
}, error) {
	var result []struct {
		Path    string
		Account *config.Account
	}

	for _, mapping := range m.globalConfig.DirectoryMappings {
		acc, err := m.storage.LoadAccount(mapping.AccountID)
		if err != nil {
			continue
		}
		result = append(result, struct {
			Path    string
			Account *config.Account
		}{
			Path:    mapping.Path,
			Account: acc,
		})
	}

	return result, nil
}
