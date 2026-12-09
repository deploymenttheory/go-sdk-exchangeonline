// Package exchangeonline provides a configurable Exchange Online client.
package exchangeonline

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strings"

	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline/auth"
	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline/internal/session"
)

// Client holds a typed service registry and its original session.
type Client struct {
	ExchangeOnline *Services
	services       *Services
}

// Services is the Exchange Online resource registry for one client session.
type Services struct {
	session *session.Session
}

// AuthConfig supplies a binding and a caller-owned credential provider.
type AuthConfig struct {
	Binding  auth.Binding
	Provider auth.Provider
}

// SessionInfo describes the local connection binding without credentials.
type SessionInfo = auth.Binding

var (
	ErrClosed        = session.ErrClosed
	ErrInvalidOption = errors.New("invalid Exchange Online client option")
	ErrInvalidConfig = errors.New("invalid Exchange Online client configuration")
)

// ConfigError identifies an invalid field without exposing its value.
type ConfigError struct {
	Field string
}

func (e *ConfigError) Error() string {
	return "invalid Exchange Online client configuration field " + e.Field
}

// Unwrap allows errors.Is to identify configuration failures.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

type options struct {
	auth *AuthConfig
	http *http.Client
}

// ClientOption changes the local client configuration before validation.
type ClientOption func(*options) error

// WithAuthConfig replaces the authentication configuration.
func WithAuthConfig(config *AuthConfig) ClientOption {
	return func(o *options) error {
		o.auth = config
		return nil
	}
}

// WithTokenProvider replaces the binding and borrows a caller-owned provider.
func WithTokenProvider(binding auth.Binding, provider auth.Provider) ClientOption {
	return WithAuthConfig(&AuthConfig{Binding: binding, Provider: provider})
}

// WithProvider borrows a provider while preserving the selected binding.
func WithProvider(provider auth.Provider) ClientOption {
	return func(o *options) error {
		var config AuthConfig
		if o.auth != nil {
			config = *o.auth
		}
		config.Provider = provider
		o.auth = &config
		return nil
	}
}

// WithHTTPClient borrows the client's transport and copies its configuration.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(o *options) error {
		if client == nil {
			return fmt.Errorf("HTTP client is required: %w", ErrInvalidOption)
		}
		o.http = client
		return nil
	}
}

// NewClient constructs a client locally. Later options take precedence.
func NewClient(config *AuthConfig, opts ...ClientOption) (*Client, error) {
	o := options{auth: config}
	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("nil client option: %w", ErrInvalidOption)
		}
		if err := opt(&o); err != nil {
			return nil, err
		}
	}
	if err := validateAuth(o.auth); err != nil {
		return nil, err
	}
	if o.http != nil && (o.http.Timeout < 0 || isTypedNil(o.http.Transport)) {
		return nil, fmt.Errorf("invalid HTTP client configuration: %w", ErrInvalidOption)
	}
	services := &Services{session: session.New(o.auth.Binding, o.auth.Provider, o.http)}
	return &Client{ExchangeOnline: services, services: services}, nil
}

// NewClientFromEnv reads EXO_ identity settings, then applies explicit options.
// Supply a provider via WithProvider or override the binding with WithTokenProvider.
func NewClientFromEnv(opts ...ClientOption) (*Client, error) {
	return NewClient(&AuthConfig{Binding: auth.Binding{
		TenantID:              os.Getenv("EXO_TENANT_ID"),
		Cloud:                 os.Getenv("EXO_CLOUD"),
		IdentityID:            os.Getenv("EXO_IDENTITY_ID"),
		Mode:                  auth.Mode(os.Getenv("EXO_AUTH_MODE")),
		DelegatedOrganization: os.Getenv("EXO_DELEGATED_ORGANIZATION"),
	}}, opts...)
}

// SessionInfo returns local identity information without authentication or I/O.
func (c *Client) SessionInfo() (SessionInfo, error) {
	if c == nil || c.services == nil {
		return SessionInfo{}, ErrClosed
	}
	return c.services.session.Info()
}

// Close invalidates the session. It may be called repeatedly and leaves
// caller-owned providers and transports available for use by other clients.
func (c *Client) Close() error {
	if c != nil && c.services != nil {
		c.services.session.Close()
	}
	return nil
}

func validateAuth(config *AuthConfig) error {
	if config == nil {
		return &ConfigError{Field: "auth"}
	}
	for _, field := range []struct{ name, value string }{
		{"tenant_id", config.Binding.TenantID},
		{"cloud", config.Binding.Cloud},
		{"identity_id", config.Binding.IdentityID},
	} {
		if strings.TrimSpace(field.value) == "" {
			return &ConfigError{Field: field.name}
		}
	}
	if config.Binding.Mode != auth.Delegated && config.Binding.Mode != auth.Application {
		return &ConfigError{Field: "mode"}
	}
	if config.Provider == nil || isTypedNil(config.Provider) {
		return &ConfigError{Field: "provider"}
	}
	return nil
}

func isTypedNil(value any) bool {
	switch v := reflect.ValueOf(value); v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}
