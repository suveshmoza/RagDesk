package config

import "strings"

type Secret string

// Returns a redacted `string` representation of the secret.
func (s Secret) String() string {
	return "[redacted]"
}

// Returns the `string` value of the secret.
func (s Secret) Value() string {
	return string(s)
}

// Returns `true` if the secret is set and not empty.
func (s Secret) Set() bool {
	return strings.TrimSpace(string(s)) != ""
}
