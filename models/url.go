package models

import (
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"strings"
)

func GenerateShortURL() string {
	randomBytes := make([]byte, 6)
	_, err := rand.Read(randomBytes)
	
	if err != nil {
		panic(err)
	}
	return base64.URLEncoding.EncodeToString(randomBytes)[:6]
}

func IsValidURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	
	if parsed.Scheme == "" || parsed.Host == "" {
		return false
	}
	
	if !strings.HasPrefix(parsed.Scheme, "http") {
		return false
	}
	
	return true
}
