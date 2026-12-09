<!-- weave-backlog:exchangeonline:v1:AUTH-05 -->
Backlog ID `AUTH-05` · [EPIC-AUTH](EPIC-AUTH.md) · [INDEX](INDEX.md)

## Outcome

Call Exchange with a supplied access token or caller-owned renewable provider, bound to the intended tenant, identity, cloud, mode and resource.

## Implementation

**Needs the maintainer.** For live acceptance provide a disposable read-only Exchange session/token through a protected local credential source. Supply distinct delegated and app-only bindings when available. Keep token values out of command arguments and evidence.

### Read first

The base repository is a template. Every Go path named below is planned. Recheck the base inventory against current main before editing. Read the connection parameters and mode restrictions, then recheck them against the pinned package. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

### Changes

1. Implement explicit static-token and external-provider constructors using the credential interface in exchangeonline/auth. Accept declared binding and expiry metadata. Fail on a mismatched binding, missing expiry or expired static token before HTTP dispatch. Treat access tokens as opaque and document responsibility for supplying trustworthy metadata.
2. Call renewable providers with the context and resource request. Use the session cache for valid tokens. When expired, coordinate refresh for equivalent bindings, preserve cancellation and avoid caching errors. Close only session-owned resources.
3. Supply static-token and renewable-provider integration profiles and examples using protected local sources. A renewable profile must be able to produce a second token after expiry.
4. Implement the named verification tests below, plus a selectable integration-only profile factory under the proposed tests/integration/authprofiles directory. Document the protected local configuration required by each factory. Expose only credential-safe observations.

### Out of scope

Implementing the caller’s real token issuer belongs to the consumer.

### Notes for the implementer

The CORE-01 contract is `auth.Provider.AcquireToken(context.Context, TokenRequest) (Token, error)`. Its binding distinguishes tenant, cloud, identity, mode and customer context. Each request supplies the resource audience and scope. Exercise this interface through public construction wherever the feature is selected.

## Acceptance criteria

- [ ] Static tokens are usable only within their explicit lifetime and binding.
- [ ] Concurrent expiry triggers one provider refresh per binding and errors remain recoverable.

## Verification

1. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestExternalTokenBinding$'`. Use a controlled clock and opaque sentinel token. Check exact binding success plus table cases changing tenant, identity, cloud, mode, delegated customer, authority, requested scope and audience. Zero-expiry and expired tokens must yield an error before use and diagnostics must omit the sentinel. Require the named test to execute and pass on its applicable host.
2. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestExternalTokenRefresh$'`. Exercise simultaneous requests on two sessions, expiry, failed refresh, a cancelled waiter and recovery. Assert the provider sees intended resource and context, simultaneous requests differing only in scope or only in authority receive separate provider calls and tokens, successful refresh is shared within one binding, and closing the client leaves its caller-owned provider usable. Require the named test to execute and pass on its applicable host.

**Tenant evidence handoff.** EPIC-AUTH owns integrated command authorization after the provider and PILOT-02 merge. Using a lab-authorized mailbox in `EXO_PILOT_MAILBOX`, select each profile with `EXO_PILOT_AUTH_PROFILE` and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v`. Run static-token and renewable-provider against the mailbox pilot and report grant class. Also verify an expired supplied token produces the expected acquisition error locally. Attach the redacted evidence to EPIC-AUTH by mode, platform, cloud, route and command.

## Dependencies

Direct blocker — [CORE-01](CORE-01.md) supplies a client that exposes caller-owned credential lifetimes and the bound token-request fields.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Cache and acquisition keys must preserve all authority and resource boundaries. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps)

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **authentication**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Check the current default branch before implementation. Assign an SDK engineer familiar with OAuth and the target platform. Suggested PR title `feat(auth): bind external tokens and renewable providers`.

## Architecture decision alignment

Use a client-owned session, explicit credential choice and per-resource binding as agreed in [INDEX](INDEX.md). Attach a compilable public example to the provider's package. Cache and acquisition keys must preserve all authority and resource boundaries.
