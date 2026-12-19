package reviewermodel

import (
	"encoding/json"
	"strings"
)

// DefaultModelOf returns the "model" setting of an OpenCode config document and
// nothing else. The document is parsed, never kept.
func DefaultModelOf(content []byte) (string, error) {
	if strings.TrimSpace(string(content)) == "" {
		return "", nil
	}
	var cfg struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(content, &cfg); err != nil {
		return "", err
	}
	return strings.TrimSpace(cfg.Model), nil
}
