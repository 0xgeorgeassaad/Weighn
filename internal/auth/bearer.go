package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	if auth == "" {
		return "", errors.New("missing Authorization header")
	}

	// extracts the token but also returns if the prefix exists or not
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok {
		return "", errors.New("Authorization header is not a Bearer token")
	}

	if token == "" {
		return "", errors.New("empty bearer token")
	}

	return token, nil
}

func GetAPIKey(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	if auth == "" {
		return "", errors.New("missing Authorization header")
	}

	// extracts the token but also returns if the prefix exists or not
	apiKey, ok := strings.CutPrefix(auth, "ApiKey ")
	if !ok {
		return "", errors.New("Authorization header is not a Bearer token")
	}

	if apiKey == "" {
		return "", errors.New("empty api key")
	}

	return apiKey, nil
}
