package parsing

import (
	"encoding/base64"
	"net/url"
)

// Matches if input is base64 format
func IsBase64(input string) (matches bool) {
	_, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		matches = false
	} else {
		matches = true
	}
	return
}

// Checks if URL is https
func IsHTTPSURL(input string) (matches bool) {
	u, err := url.Parse(input)
	if err != nil || u.Scheme != "https" {
		return
	}
	matches = true
	return
}
