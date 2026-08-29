package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetApiKey returns the api key from the request
// Example : Authorization: Apikey <api_key>
func GetApiKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no authentication info found ")
	}
	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return "", errors.New("maliFormed  auth header ")
	}
	if vals[0] != "Apikey" {
		return "", errors.New("maliFormed first part of auth header ")
	}
	return vals[1], nil
}
