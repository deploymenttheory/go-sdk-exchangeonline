// Package session owns client lifecycle and resource-bound token requests.
package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline/auth"
)

var (
	ErrClosed         = errors.New("client session is closed")
	ErrInvalidRequest = errors.New("token request needs a context, trusted authority and audience")
	ErrTokenExpired   = errors.New("access token expired")
)

// Session binds the caller's dependencies to one identity and lifecycle.
type Session struct {
	binding  auth.Binding
	provider auth.Provider
	http     http.Client
	closed   atomic.Bool
}

// New copies client configuration and borrows the provider and transport.
func New(binding auth.Binding, provider auth.Provider, httpClient *http.Client) *Session {
	s := &Session{binding: binding, provider: provider}
	if httpClient != nil {
		s.http = *httpClient
	}
	return s
}

// Info returns the credential-free binding as a copy.
func (s *Session) Info() (auth.Binding, error) {
	if s == nil || s.closed.Load() {
		return auth.Binding{}, ErrClosed
	}
	return s.binding, nil
}

// Close invalidates future use of this session.
func (s *Session) Close() {
	if s != nil {
		s.closed.Store(true)
	}
}

// HTTPClient returns a fresh copy of the client for the route transport.
func (s *Session) HTTPClient() (*http.Client, error) {
	if _, err := s.Info(); err != nil {
		return nil, err
	}
	client := s.http
	return &client, nil
}

// AcquireToken requests a token only for this session. The route adapter must
// validate the receiver and the authority before passing them here.
func (s *Session) AcquireToken(
	ctx context.Context,
	authority, audience, scope string,
) (auth.Token, error) {
	binding, err := s.Info()
	if err != nil {
		return auth.Token{}, err
	}
	if ctx == nil || strings.TrimSpace(authority) == "" || strings.TrimSpace(audience) == "" {
		return auth.Token{}, ErrInvalidRequest
	}
	if err := ctx.Err(); err != nil {
		return auth.Token{}, fmt.Errorf("acquire Exchange token: %w", err)
	}
	token, err := s.provider.AcquireToken(ctx, auth.TokenRequest{
		Binding: binding, Authority: authority, Audience: audience, Scope: scope,
	})
	if err != nil {
		return auth.Token{}, fmt.Errorf("acquire Exchange token: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return auth.Token{}, fmt.Errorf("acquire Exchange token: %w", err)
	}
	if s.closed.Load() {
		return auth.Token{}, ErrClosed
	}
	if token.ExpiresAt().IsZero() {
		return auth.Token{}, auth.ErrInvalidToken
	}
	if !token.ExpiresAt().After(time.Now()) {
		return auth.Token{}, ErrTokenExpired
	}
	return token, nil
}
