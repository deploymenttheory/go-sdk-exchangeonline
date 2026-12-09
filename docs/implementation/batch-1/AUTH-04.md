<!-- weave-backlog:exchangeonline:v1:AUTH-04 -->
Backlog ID `AUTH-04` · [EPIC-AUTH](EPIC-AUTH.md) · [INDEX](INDEX.md)

## Outcome

Acquire Exchange tokens using the host system-assigned identity or an explicitly selected user-assigned identity on supported Azure hosts.

## Implementation

**Needs the maintainer.** For live proof supply an eligible Azure compute host, enabled system identity, designated user-assigned identity and appropriate Exchange reader grants. Compare each identity with Connect-ExchangeOnline on an eligible host.

### Read first

The base repository is a template. Every Go path named below is planned. Recheck the base inventory against current main before editing. Read the connection parameters and mode restrictions, then recheck them against the pinned package. [Managed identities for Exchange Online](https://learn.microsoft.com/en-us/powershell/exchange/connect-exo-powershell-managed-identity?view=exchange-ps) · [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

### Changes

1. Add system and user-assigned credential modes in exchangeonline/auth using the Azure identity SDK managed-identity provider. Forward the requested Exchange resource and the specified client ID for ManagedIdentityAccountId. Document eligible Azure hosts, the primary onmicrosoft.com organization, the user-assigned identity client ID attached to the host, Exchange.ManageAsApp grant and Exchange RBAC for module-route acceptance.
2. Use the selected identity provider exclusively. Honor cancellation and surface unavailable-host, missing-identity and denied-resource errors distinctly where the provider exposes them. Validate ambiguous or empty selectors before the request.
3. Add examples and test profiles managed-system and managed-user using the current host identity endpoint. Represent host eligibility in the acceptance matrix.
4. Implement the named verification tests below, plus a selectable integration-only profile factory under the proposed tests/integration/authprofiles directory. Document the protected local configuration required by each factory. Expose only credential-safe observations.

### Out of scope

Granting Azure infrastructure or roles belongs to the maintainer.

### Notes for the implementer

The CORE-01 contract is `auth.Provider.AcquireToken(context.Context, TokenRequest) (Token, error)`. Its binding distinguishes tenant, cloud, identity, mode and customer context. Each request supplies the resource audience and scope. Exercise this interface through public construction wherever the feature is selected.

## Acceptance criteria

- [ ] Both identity selectors and the requested resource reach the managed identity endpoint.
- [ ] An unavailable endpoint or invalid selector fails without fetching another credential.

## Verification

1. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestManagedIdentitySelection$'`. Inject an isolated managed identity endpoint fixture. Assert system mode omits the user selector, user mode sends its configured client ID, both target the requested Exchange audience, and simultaneous differently bound sessions stay separate. Require the named test to execute and pass on its applicable host.
2. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestManagedIdentityFailures$'`. Assert an empty user-mode selector and a system-mode selector conflict fail before any endpoint calls. Inject a well-formed but rejected client ID, missing endpoint and a cancelled context. Assert typed failures, no fallback credential requests and redacted identity-header secrets. Require the named test to execute and pass on its applicable host.

**Tenant evidence handoff.** EPIC-AUTH owns integrated command authorization after the provider and PILOT-02 merge. Using a lab-authorized mailbox in `EXO_PILOT_MAILBOX`, select each profile with `EXO_PILOT_AUTH_PROFILE` and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v`. Run managed-system and managed-user from eligible hosts and report host type and authorization outcome for each identity. An unavailable Azure host leaves live evidence pending. Attach the redacted evidence to EPIC-AUTH by mode, platform, cloud, route and command.

## Dependencies

Direct blocker — [CORE-01](CORE-01.md) supplies the session contract that passes bound identity and resource to the managed-identity provider.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Selecting a user-assigned identity must never silently select the system identity. [Managed identities for Exchange Online](https://learn.microsoft.com/en-us/powershell/exchange/connect-exo-powershell-managed-identity?view=exchange-ps) · [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps)

## Planning

Milestone **Exchange authentication parity**. Priority **P1**. Component **authentication**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Check the current default branch before implementation. Assign an SDK engineer familiar with OAuth and the target platform. Suggested PR title `feat(auth): authenticate with azure managed identities`.

## Architecture decision alignment

Use a client-owned session, explicit credential choice and per-resource binding as agreed in [INDEX](INDEX.md). Attach a compilable public example to the provider's package. Selecting a user-assigned identity must never silently select the system identity.
