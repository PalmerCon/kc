package dotenv

import (
	"fmt"
	"os"
	"regexp"

	"github.com/joho/godotenv"
)

// kcRefRegex matches kc://KEY_NAME patterns
var kcRefRegex = regexp.MustCompile(`kc://([a-zA-Z0-9_-]+)`)

// KeychainInterface defines the methods needed to retrieve secrets
type KeychainInterface interface {
	GetSecret(key string) (string, error)
}

// LoadAndResolve loads a .env file and resolves all kc:// references
func LoadAndResolve(path string, km KeychainInterface) (map[string]string, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf(".env file not found: %s", path)
	}

	// Load .env file
	envMap, err := godotenv.Read(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read .env file: %w", err)
	}

	// Resolve kc:// references
	for k, v := range envMap {
		resolved, err := resolveValue(v, km)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve %s: %w", k, err)
		}
		envMap[k] = resolved
	}

	return envMap, nil
}

// resolveValue replaces all kc:// references in a value with actual secrets
func resolveValue(value string, km KeychainInterface) (string, error) {
	var resolveErr error

	resolved := kcRefRegex.ReplaceAllStringFunc(value, func(match string) string {
		// Extract key from kc://KEY
		matches := kcRefRegex.FindStringSubmatch(match)
		if len(matches) < 2 {
			resolveErr = fmt.Errorf("invalid kc reference: %s", match)
			return match
		}

		key := matches[1]
		secret, err := km.GetSecret(key)
		if err != nil {
			resolveErr = fmt.Errorf("failed to get secret '%s': %w", key, err)
			return match
		}

		return secret
	})

	if resolveErr != nil {
		return "", resolveErr
	}

	return resolved, nil
}

// HasKcReferences checks if a value contains any kc:// references
func HasKcReferences(value string) bool {
	return kcRefRegex.MatchString(value)
}

// FindKcReferences extracts all kc:// key names from a value
func FindKcReferences(value string) []string {
	matches := kcRefRegex.FindAllStringSubmatch(value, -1)
	keys := make([]string, len(matches))
	for i, match := range matches {
		if len(match) >= 2 {
			keys[i] = match[1]
		}
	}
	return keys
}
