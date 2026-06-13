package auth

import "strings"

func NormalizeUsername(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func NormalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func NormalizeMobile(value string) string {
	return strings.ReplaceAll(strings.TrimSpace(value), " ", "")
}
