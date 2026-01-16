package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	configDirName    = ".claude-accounts"
	accountsDirName  = "accounts"
	configFileName   = "config.json"
	metadataFileName = "metadata.json"
)

// Storage handles loading and saving ccam configuration
type Storage struct {
	basePath string
}

// NewStorage creates a new Storage instance
func NewStorage() (*Storage, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	basePath := filepath.Join(home, configDirName)
	return &Storage{basePath: basePath}, nil
}

// BasePath returns the base configuration path
func (s *Storage) BasePath() string {
	return s.basePath
}

// EnsureDirectories creates the necessary directory structure
func (s *Storage) EnsureDirectories() error {
	dirs := []string{
		s.basePath,
		filepath.Join(s.basePath, accountsDirName),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// LoadGlobalConfig loads the global configuration
func (s *Storage) LoadGlobalConfig() (*GlobalConfig, error) {
	configPath := filepath.Join(s.basePath, configFileName)

	data, err := os.ReadFile(configPath)
	if os.IsNotExist(err) {
		// Return default config if file doesn't exist
		return &GlobalConfig{
			ShowAccountPrompt: true,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config GlobalConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// SaveGlobalConfig saves the global configuration
func (s *Storage) SaveGlobalConfig(config *GlobalConfig) error {
	configPath := filepath.Join(s.basePath, configFileName)

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// AccountConfigPath returns the path to an account's Claude config directory
func (s *Storage) AccountConfigPath(accountID string) string {
	return filepath.Join(s.basePath, accountsDirName, accountID, ".claude")
}

// AccountMetadataPath returns the path to an account's metadata file
func (s *Storage) AccountMetadataPath(accountID string) string {
	return filepath.Join(s.basePath, accountsDirName, accountID, metadataFileName)
}

// LoadAccount loads an account's metadata
func (s *Storage) LoadAccount(accountID string) (*Account, error) {
	metadataPath := s.AccountMetadataPath(accountID)

	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read account metadata: %w", err)
	}

	var account Account
	if err := json.Unmarshal(data, &account); err != nil {
		return nil, fmt.Errorf("failed to parse account metadata: %w", err)
	}

	return &account, nil
}

// SaveAccount saves an account's metadata
func (s *Storage) SaveAccount(account *Account) error {
	accountDir := filepath.Join(s.basePath, accountsDirName, account.ID)
	if err := os.MkdirAll(accountDir, 0700); err != nil {
		return fmt.Errorf("failed to create account directory: %w", err)
	}

	// Ensure Claude config directory exists for this account
	claudeConfigDir := s.AccountConfigPath(account.ID)
	if err := os.MkdirAll(claudeConfigDir, 0700); err != nil {
		return fmt.Errorf("failed to create Claude config directory: %w", err)
	}

	metadataPath := s.AccountMetadataPath(account.ID)
	data, err := json.MarshalIndent(account, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal account metadata: %w", err)
	}

	if err := os.WriteFile(metadataPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write account metadata: %w", err)
	}

	return nil
}

// DeleteAccount removes an account and its configuration
func (s *Storage) DeleteAccount(accountID string) error {
	accountDir := filepath.Join(s.basePath, accountsDirName, accountID)
	if err := os.RemoveAll(accountDir); err != nil {
		return fmt.Errorf("failed to delete account directory: %w", err)
	}
	return nil
}

// ListAccounts returns all configured accounts
func (s *Storage) ListAccounts() ([]*Account, error) {
	accountsDir := filepath.Join(s.basePath, accountsDirName)

	entries, err := os.ReadDir(accountsDir)
	if os.IsNotExist(err) {
		return []*Account{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read accounts directory: %w", err)
	}

	var accounts []*Account
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		account, err := s.LoadAccount(entry.Name())
		if err != nil {
			// Skip accounts with invalid metadata
			continue
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

// FindAccountByAlias finds an account by its alias
func (s *Storage) FindAccountByAlias(alias string) (*Account, error) {
	accounts, err := s.ListAccounts()
	if err != nil {
		return nil, err
	}

	for _, account := range accounts {
		if account.Alias == alias {
			return account, nil
		}
	}

	return nil, fmt.Errorf("account with alias '%s' not found", alias)
}

// FindAccountByAliasOrID finds an account by alias or ID
func (s *Storage) FindAccountByAliasOrID(identifier string) (*Account, error) {
	accounts, err := s.ListAccounts()
	if err != nil {
		return nil, err
	}

	for _, account := range accounts {
		if account.Alias == identifier || account.ID == identifier {
			return account, nil
		}
	}

	return nil, fmt.Errorf("account '%s' not found", identifier)
}
