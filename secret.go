package tinyflags

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// redactedSecret is the fixed representation of a secret, including empty secrets.
const redactedSecret = "[REDACTED]"

// Secret holds a sensitive string and protects it from ordinary formatting and serialization.
// It is not a security boundary against reflection, memory inspection or explicit disclosure.
type Secret struct {
	value string               // Underlying sensitive value.
	mask  *func(string) string // Optional custom representation.
}

// NewSecret creates a secret from a string.
func NewSecret(value string) Secret { return Secret{value: value} }

// Reveal returns the underlying sensitive value.
func (s Secret) Reveal() string { return s.value }

// IsZero reports whether the secret is empty.
func (s Secret) IsZero() bool { return s.value == "" }

// IsBlank reports whether the secret is empty or whitespace-only.
func (s Secret) IsBlank() bool { return strings.TrimSpace(s.value) == "" }

// WithStringMaskFn returns a copy with a custom mask; nil restores default redaction.
func (s Secret) WithStringMaskFn(fn func(string) string) Secret {
	s.mask = nil
	if fn != nil {
		s.mask = &fn
	}
	return s
}

// String returns the masked representation.
func (s Secret) String() string {
	if s.mask != nil {
		return (*s.mask)(s.value)
	}
	return redactedSecret
}

// GoString returns the fixed redacted Go representation.
func (s Secret) GoString() string { return s.String() }

// Format redacts the secret regardless of the formatting verb, width or precision.
func (s Secret) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, s.String()) }

// LogValue returns the redacted structured log value.
func (s Secret) LogValue() slog.Value { return slog.StringValue(s.String()) }

// MarshalJSON serializes only the redacted representation.
func (s Secret) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

// MarshalText serializes only the redacted representation.
func (s Secret) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// MarshalYAML serializes only the redacted representation.
func (s Secret) MarshalYAML() (any, error) { return s.String(), nil }
