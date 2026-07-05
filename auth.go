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

// Load dari env: CLIENT_AUTH_TOKENS=itsupport-01:token123,itsupport-02:token456
func loadClientTokens() map[string]string {
	tokens := make(map[string]string)

	raw := os.Getenv("CLIENT_AUTH_TOKENS")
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

func validateClientToken(tokens map[string]string, clientName, token string) bool {
	expected, ok := tokens[clientName]
	if !ok {
		return false
	}
	return expected == token
}

// Load dari env
func loadAllowedOrigins() map[string]bool {
	origins := make(map[string]bool)

	raw := os.Getenv("ALLOWED_ORIGINS")
	if raw == "" {
		return origins
	}

	for _, o := range strings.Split(raw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins[o] = true
		}
	}

	return origins
}
