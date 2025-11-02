package keychain

import (
	"fmt"

	kc "github.com/keybase/go-keychain"
)

const serviceName = "kc"

// Manager handles operations with macOS Keychain
type Manager struct {
	service string
}

// New creates a new Keychain Manager with the default service name
func New() *Manager {
	return &Manager{service: serviceName}
}

// AddSecret adds or updates a secret in the Keychain
func (m *Manager) AddSecret(key, value string) error {
	// Delete existing item if it exists (update behavior)
	_ = m.DeleteSecret(key)

	item := kc.NewGenericPassword(m.service, key, "", []byte(value), "")
	item.SetSynchronizable(kc.SynchronizableNo) // Don't sync to iCloud
	item.SetAccessible(kc.AccessibleWhenUnlocked)

	err := kc.AddItem(item)
	if err != nil {
		return fmt.Errorf("failed to add secret to keychain: %w", err)
	}

	return nil
}

// GetSecret retrieves a secret from the Keychain
func (m *Manager) GetSecret(key string) (string, error) {
	query := kc.NewItem()
	query.SetSecClass(kc.SecClassGenericPassword)
	query.SetService(m.service)
	query.SetAccount(key)
	query.SetMatchLimit(kc.MatchLimitOne)
	query.SetReturnData(true)

	results, err := kc.QueryItem(query)
	if err != nil {
		return "", fmt.Errorf("failed to query keychain: %w", err)
	}
	if len(results) != 1 {
		return "", fmt.Errorf("secret not found: %s", key)
	}

	return string(results[0].Data), nil
}

// DeleteSecret removes a secret from the Keychain
func (m *Manager) DeleteSecret(key string) error {
	item := kc.NewItem()
	item.SetSecClass(kc.SecClassGenericPassword)
	item.SetService(m.service)
	item.SetAccount(key)

	err := kc.DeleteItem(item)
	if err != nil && err != kc.ErrorItemNotFound {
		return fmt.Errorf("failed to delete secret: %w", err)
	}

	return nil
}

// ListSecrets returns a list of all secret keys stored in the Keychain
func (m *Manager) ListSecrets() ([]string, error) {
	query := kc.NewItem()
	query.SetSecClass(kc.SecClassGenericPassword)
	query.SetService(m.service)
	query.SetMatchLimit(kc.MatchLimitAll)
	query.SetReturnAttributes(true)

	results, err := kc.QueryItem(query)
	if err != nil {
		// If no items found, return empty list
		if err == kc.ErrorItemNotFound {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to list secrets: %w", err)
	}

	keys := make([]string, len(results))
	for i, result := range results {
		keys[i] = result.Account
	}

	return keys, nil
}
