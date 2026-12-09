// Package auth defines credentials for a single Exchange Online client session.
package auth

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Mode distinguishes a signed-in user from an app-only identity.
type Mode string

const (
	Delegated   Mode = "delegated"
	Application Mode = "application"
)

// Binding identifies the client session that owns a token request.
type Binding struct {
	TenantID              string
	Cloud                 string
	IdentityID            string
	Mode                  Mode
	DelegatedOrganization string
}

// TokenRequest asks for a token bound to an operation's trusted authority,
// resource audience and scope. An empty scope requests the resource default.
type TokenRequest struct {
	Binding
	Authority string
	Audience  string
	Scope     string
}

// Provider acquires Exchange tokens under the caller's context. The client
// borrows the provider and may invoke it concurrently.
type Provider interface {
	AcquireToken(context.Context, TokenRequest) (Token, error)
}

var ErrInvalidToken = errors.New("access token and expiration are required")

// Token holds an opaque access token and its expiration.
type Token struct {
	value     string
	expiresAt time.Time
}

// NewToken constructs a token from the credential provider's response.
func NewToken(value string, expiresAt time.Time) (Token, error) {
	if strings.TrimSpace(value) == "" || expiresAt.IsZero() {
		return Token{}, ErrInvalidToken
	}
	return Token{value: value, expiresAt: expiresAt}, nil
}

// Value returns the access token for use in an Authorization header.
func (t Token) Value() string { return t.value }

// ExpiresAt returns the expiration supplied by the credential provider.
func (t Token) ExpiresAt() time.Time { return t.expiresAt }

// String redacts the access token from formatted diagnostics.
func (t Token) String() string { return "[redacted access token]" }

// GoString redacts the access token from Go-syntax diagnostics.
func (t Token) GoString() string { return t.String() }
