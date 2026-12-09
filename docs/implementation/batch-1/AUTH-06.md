<!-- weave-backlog:exchangeonline:v1:AUTH-06 -->
Backlog ID `AUTH-06` · [EPIC-AUTH](EPIC-AUTH.md) · [INDEX](INDEX.md)

## Outcome

Resolve service routing, token audience and authority for the selected Exchange cloud and partner-delegated organization. Keep resource-specific permissions explicit.

## Implementation

**Needs the maintainer.** For live proof provide each available national-cloud tenant or eligible partner/customer relationship and reader rights. Supply authorized endpoint override values only if a custom deployment is being verified.

### Read first

The base repository is a template. Every Go path named below is planned. Recheck the base inventory against current main before editing. Read the connection parameters and mode restrictions, then recheck them against the pinned package. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [Entra national cloud authorities](https://learn.microsoft.com/en-us/entra/identity-platform/msal-national-cloud) · [Admin API authentication](https://learn.microsoft.com/en-us/exchange/reference/admin-api-authentication) · [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

### Changes

1. Create profiles in exchangeonline/auth for worldwide/GCC, GCC High, DoD and China. Record, by route, the source for authority, service base, OAuth audience and mailbox routing hints. Use the pinned module and Microsoft sources for each default. Keep legacy Germany as retired. Distinguish unsourced routes (unavailable) from source-backed candidates eligible for explicit lab validation. Promote candidates to verified only on positive live evidence.
2. Implement equivalent explicit connection URI and authorization endpoint overrides with validation. Keep home tenant, delegated customer organization and requested resource distinct. Reject invalid schemes and routes lacking independently trusted issuer and service recipient origins. Validate identity-provider redirects before credential submission and service redirects before attaching bearer credentials. Never relabel a PowerShell connection URI as a REST base without route evidence.
3. Add separate home and delegated-customer profile factories, a cloud support table and redacted examples. Show that an EXO module grant and public Admin API grant have separate requirements.
4. Implement the named verification tests below, plus a selectable integration-only profile factory under the proposed tests/integration/authprofiles directory. Document the protected local configuration required by each factory. Expose only credential-safe observations.

### Out of scope

Server routing for individual commands belongs to the protocol and resource tickets.

### Notes for the implementer

The CORE-01 contract is `auth.Provider.AcquireToken(context.Context, TokenRequest) (Token, error)`. Its binding distinguishes tenant, cloud, identity, mode and customer context. Each request supplies the resource audience and scope. Exercise this interface through public construction wherever the feature is selected.

## Acceptance criteria

- [ ] Each cloud and supported route resolves independently to sourced profile values.
- [ ] Partner contexts, overrides and token bindings preserve the intended customer and destination.

## Verification

1. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestExchangeCloudProfiles$'`. Table-test all named clouds and route statuses against source-cited fixtures. Check exact URLs and audiences for verified combinations. Germany and unsourced routes return unavailable. A documented candidate can enter the lab without being advertised as verified. Require the named test to execute and pass on its applicable host.
2. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestExchangeDelegationBinding$'`. Use a home tenant with two customer contexts, missing relationship policy fixtures and independent authority/connection overrides. Assert separate bindings, correct target on service requests, rejected insecure endpoints, and zero credential or token sends to untrusted redirect collectors for both authority and service overrides and redacted outcomes. Server-side RBAC denial remains visible in the live harness. Require the named test to execute and pass on its applicable host.

**Tenant evidence handoff.** EPIC-AUTH owns integrated command authorization after the provider and PILOT-02 merge. Using a lab-authorized mailbox in `EXO_PILOT_MAILBOX`, select each profile with `EXO_PILOT_AUTH_PROFILE` and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v`. Run the configured home and delegated profile once per available cloud. For the negative control set EXO_PILOT_EXPECT_DENIAL=true and use an account without permission to read the disposable mailbox and record the expected service authorization denial. Unavailable clouds remain open in the parity matrix. Attach the redacted evidence to EPIC-AUTH by mode, platform, cloud, route and command.

## Dependencies

Direct blocker — [CORE-01](CORE-01.md) supplies a session that exposes separate home tenant, cloud, customer and operation audience/scope fields.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

An authority URL, token audience and Exchange service host are independently sourced values. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [Entra national cloud authorities](https://learn.microsoft.com/en-us/entra/identity-platform/msal-national-cloud) · [Admin API authentication](https://learn.microsoft.com/en-us/exchange/reference/admin-api-authentication)

## Planning

Milestone **Exchange authentication parity**. Priority **P1**. Component **authentication**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Check the current default branch before implementation. Assign an SDK engineer familiar with OAuth and the target platform. Suggested PR title `feat(auth): resolve exchange cloud and delegated customer contexts`.

## Architecture decision alignment

Use a client-owned session, explicit credential choice and per-resource binding as agreed in [INDEX](INDEX.md). Attach a compilable public example to the provider's package. An authority URL, token audience and Exchange service host are independently sourced values.
