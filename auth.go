package main

import (
	"os"
	"strings"
)

// Load dari env variable: STORE_TOKENS=store-bdg-01:token123,store-jkt-01:token456
func loadTokens() map[string]string {
	tokens := make(map[string]string)

	raw := os.Getenv("STORE_TOKENS")
	if raw == "" {
		return tokens
	}

	for _, pair := range strings.Split(raw, ",") {
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) == 2 {
			tokens[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	return tokens
}

func validateToken(tokens map[string]string, storeID, token string) bool {
	expected, ok := tokens[storeID]
	if !ok {
		return false
	}
	return expected == token
}
