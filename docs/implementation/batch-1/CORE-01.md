<!-- weave-backlog:exchangeonline:v1:CORE-01 -->
Backlog ID `CORE-01` · Epic EPIC-CORE · Product baseline INDEX

## Outcome

Give callers a locally configured Exchange client, a typed ExchangeOnline service registry, and an isolated session. Give credential implementers a stable request/provider seam.

## Implementation

**Needs the maintainer.** None.

### Read first

Recheck the named sources against the current default branch before editing. The base is `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Report any material change on this issue. At the base, the target has no go.mod or Go packages. The lint workflow reads go.mod. Review the [Teams constructor](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/client.go) and [provider contract](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/auth/provider.go).

### Changes

1. Create the root Go module `github.com/deploymenttheory/go-sdk-exchangeonline` and public package `exchangeonline`. Add `NewClient(authConfig *AuthConfig, opts ...ClientOption)`, `NewClientFromEnv(opts ...ClientOption)`, `Client.ExchangeOnline` as a typed Services registry, credential-free `SessionInfo` and idempotent `Close`. Keep construction local and define documented EXO-prefixed environment defaults, explicit option precedence, and typed validation and closed-client errors.
2. In `exchangeonline/auth` define the provider seam `AcquireToken(context.Context, TokenRequest) (Token, error)`, with an opaque access token and expiry. Bind the session to cloud, home tenant, credential mode, identity and optional target organization. Pass the route-specific audience, explicitly trusted issuer authority and requested scope with each token request. Provide a borrowed test/provider injection option. AUTH-05 adds production external-token behavior. Define ownership and disposal of caller-provided dependencies. Set a typed service construction hook for CORE-02 and the pilot registry.
3. Add tests for option precedence, invalid combinations, isolation, close ownership and secret-free diagnostics. Add an external-package construction example with the injected provider and invoke SessionInfo. Give the test provider and transport counters so construction I/O is observable.

4. Add the test-only package `tests/integration/authprofiles` with `Register(name string, build func() (*exchangeonline.Client,error))` and `Client(name string) (*exchangeonline.Client,error)`. Empty lookup calls NewClientFromEnv. Reject duplicate/empty registrations and nil factories at registration with a deterministic panic. Return an error on unknown nonempty lookup. Registration stores a factory without authenticating. Put registry and factories in importable ordinary .go files under this integration harness, with platform build constraints where needed. AUTH tickets register their factories in the same package so a pilot binary importing it can use them. Keep the harness out of runtime SDK imports.

### Out of scope

CORE-02 owns HTTP behavior. AUTH tickets implement credentials and cloud routing. Pilot services supply actual resource operations.

### Notes for the implementer

Registry methods must be attached to the client’s own session. Keep identity bindings and mutable state scoped to that session.

## Acceptance criteria

- [ ] Explicit construction, environment-based construction and option overrides validate locally. Invalid combinations fail before I/O and an external Go example compiles.
- [ ] Closing one client twice leaves another usable, preserves caller-owned dependencies and prevents use of the closed session. Neither session diagnostic reveals token material.

- [ ] Acceptance suites can select a named factory or construct the default client. Invalid registrations and lookups are detected.

## Verification

Add these proof entry points as part of this ticket. Attach their results to the PR, with the named live proof attached to the issue when applicable.

1. Run `go test ./exchangeonline/... -run "TestConstructorPrecedence|ExampleNewClient"`. Exercise conflicting env/explicit values and a typed invalid config, assert zero provider/transport calls and compile the public construction example.
2. Run `go test -race ./exchangeonline/... -run TestSessionIsolationAndClose`. Construct two clients with distinct bindings and a shared caller-owned spy, close one twice, retrieve the other session info and assert the closed-client error, unchanged spy ownership and absence of the seeded secret in formatted diagnostics.

3. Run `go test ./tests/integration/authprofiles -run TestProfileRegistry`. Use an external-package test importing the harness by module path. Exercise named lookup, zero calls before lookup, default lookup matching NewClientFromEnv with identical environment, unknown name, duplicate name, empty registration and nil factory.

## Dependencies

None. Ready to start.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Use the Teams-style typed registry, explicit options and isolated sessions. Keep concrete resource packages independent of the root client package.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Scope owner **SDK engineer**. The INDEX decision on Teams-style client construction and transport assigns this contract to CORE-01 at `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Suggested PR title `feat(client): construct isolated Exchange clients and service registries`.

## Architecture decision alignment

Use the Teams-style typed registry, explicit options and isolated sessions. Keep concrete resource packages independent of the root client package. The agreed product baseline INDEX records this decision. The base tree contains no product ADR.
