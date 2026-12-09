package exchangeonline

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline/auth"
)

type providerSpy struct {
	requests []auth.TokenRequest
	closed   bool
}

func (p *providerSpy) AcquireToken(_ context.Context, request auth.TokenRequest) (auth.Token, error) {
	p.requests = append(p.requests, request)
	return auth.NewToken("credential-sentinel", time.Now().Add(time.Hour))
}

func (p *providerSpy) Close() error {
	p.closed = true
	return nil
}

type transportSpy struct {
	calls  int
	closed bool
}

func (t *transportSpy) RoundTrip(_ *http.Request) (*http.Response, error) {
	t.calls++
	return nil, errors.New("unexpected HTTP request")
}

func (t *transportSpy) CloseIdleConnections() { t.closed = true }

func TestConstructorPrecedence(t *testing.T) {
	t.Setenv("EXO_TENANT_ID", "env-tenant")
	t.Setenv("EXO_CLOUD", "worldwide")
	t.Setenv("EXO_IDENTITY_ID", "env-user")
	t.Setenv("EXO_AUTH_MODE", "delegated")
	t.Setenv("EXO_DELEGATED_ORGANIZATION", "customer")
	provider := &providerSpy{}
	transport := &transportSpy{}
	httpClient := &http.Client{Transport: transport}
	fromEnv, err := NewClientFromEnv(WithProvider(provider), WithHTTPClient(httpClient))
	assertBinding(t, fromEnv, err, auth.Binding{
		TenantID: "env-tenant", Cloud: "worldwide", IdentityID: "env-user",
		Mode: auth.Delegated, DelegatedOrganization: "customer",
	})

	first := auth.Binding{TenantID: "first", Cloud: "worldwide", IdentityID: "first-app", Mode: auth.Application}
	last := auth.Binding{TenantID: "last", Cloud: "other-cloud", IdentityID: "last-app", Mode: auth.Application}
	explicit, err := NewClient(&AuthConfig{Binding: first, Provider: provider})
	assertBinding(t, explicit, err, first)
	t.Setenv("EXO_AUTH_MODE", "invalid")
	overridden, err := NewClientFromEnv(WithTokenProvider(first, provider), WithTokenProvider(last, provider))
	assertBinding(t, overridden, err, last)

	var missing *providerSpy
	_, err = NewClient(&AuthConfig{Binding: last, Provider: missing})
	var configError *ConfigError
	if !errors.As(err, &configError) || configError.Field != "provider" {
		t.Fatalf("invalid provider error = %v", err)
	}
	if len(provider.requests) != 0 || transport.calls != 0 {
		t.Fatal("constructor initiated I/O")
	}
}

func TestSessionIsolationAndClose(t *testing.T) {
	provider := &providerSpy{}
	transport := &transportSpy{}
	callerHTTP := &http.Client{Transport: transport, Timeout: time.Minute}
	first := auth.Binding{TenantID: "tenant-a", Cloud: "worldwide", IdentityID: "app-a", Mode: auth.Application}
	second := auth.Binding{TenantID: "tenant-b", Cloud: "worldwide", IdentityID: "app-b", Mode: auth.Application}
	a := newSpyClient(t, first, provider, callerHTTP)
	b := newSpyClient(t, second, provider, callerHTTP)
	callerHTTP.Timeout = 2 * time.Minute
	httpCopy, err := b.ExchangeOnline.session.HTTPClient()
	if err != nil || httpCopy.Timeout != time.Minute || httpCopy.Transport != transport {
		t.Fatalf("HTTP configuration did not preserve the copied client and shared transport: %v", err)
	}

	for range 2 {
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.SessionInfo(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed session info error = %v", err)
	}
	const authority, audience, scope = "https://issuer.example", "https://resource.example", "resource-scope"
	if _, err := a.ExchangeOnline.session.AcquireToken(t.Context(), authority, audience, scope); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed session token error = %v", err)
	}
	token, err := b.ExchangeOnline.session.AcquireToken(t.Context(), authority, audience, scope)
	if err != nil {
		t.Fatal(err)
	}
	info, err := b.SessionInfo()
	if err != nil || info != second {
		t.Fatalf("second session info = %+v, %v", info, err)
	}
	want := auth.TokenRequest{Binding: second, Authority: authority, Audience: audience, Scope: scope}
	if len(provider.requests) != 1 || provider.requests[0] != want || provider.closed || transport.closed {
		t.Fatal("client close interfered with a borrowed dependency or token binding")
	}
	if strings.Contains(fmt.Sprintf("%+v %#v %+v %#v", info, b, token, token), token.Value()) {
		t.Fatal("diagnostics exposed an access token")
	}
}

func assertBinding(t *testing.T, client *Client, err error, want auth.Binding) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := client.SessionInfo(); got != want || err != nil {
		t.Fatalf("session = %+v, %v; want %+v", got, err, want)
	}
}

func newSpyClient(t *testing.T, binding auth.Binding, provider auth.Provider, httpClient *http.Client) *Client {
	t.Helper()
	client, err := NewClient(&AuthConfig{Binding: binding, Provider: provider}, WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}
	return client
}
