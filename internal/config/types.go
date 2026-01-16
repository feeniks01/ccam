package config

import "time"

// Account represents a Claude Code account configuration
type Account struct {
	ID               string    `json:"id"`
	Alias            string    `json:"alias"`
	Email            string    `json:"email,omitempty"`
	OrganizationID   string    `json:"organization_id,omitempty"`
	OrganizationName string    `json:"organization_name,omitempty"`
	ConfigPath       string    `json:"config_path"`
	CreatedAt        time.Time `json:"created_at"`
	LastUsedAt       time.Time `json:"last_used_at"`
	IsDefault        bool      `json:"is_default"`
}

// DirectoryMapping maps a directory path pattern to an account
type DirectoryMapping struct {
	Path      string `json:"path"`
	AccountID string `json:"account_id"`
}

// GlobalConfig holds the global configuration for ccam
type GlobalConfig struct {
	DefaultAccountID  string             `json:"default_account_id,omitempty"`
	DirectoryMappings []DirectoryMapping `json:"directory_mappings,omitempty"`
	ShowAccountPrompt bool               `json:"show_account_prompt"`
}
