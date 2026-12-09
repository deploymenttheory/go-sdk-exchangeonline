<!-- weave-backlog:exchangeonline:v1:AUTH-01 -->
Backlog ID `AUTH-01` · [EPIC-AUTH](EPIC-AUTH.md) · [INDEX](INDEX.md)

## Outcome

Select an interactive browser flow with an account hint, present a device code on headless hosts, or accept user credentials where the tenant permits password sign-in. Browser and device flows must support the normal MFA challenge.

## Implementation

**Needs the maintainer.** Provide a delegated Exchange reader and consented public client registration for browser and device runs. Supply an eligible password-test account only where its existing policy permits this flow. Before the live proof, choose a host allowing each interaction.

### Read first

The base repository is a template. Every Go path named below is planned. Recheck the base inventory against current main before editing. Read the connection parameters and mode restrictions, then recheck them against the pinned package. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [Microsoft identity device flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-device-code) · [Username/password constraints](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth-ropc) · [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

### Changes

1. Add browser, device-code and username/password providers under the proposed exchangeonline/auth package. Wire into NewClient and NewClientFromEnv. Use OAuth interactive authorization code with S256 PKCE, single-use unpredictable state, and a registered loopback-only callback for browser login. Pass the optional UPN as a login hint.
2. Deliver device instructions to a caller-supplied callback and honor context deadlines while polling. Model inline credentials as an opt-in password-supply callback. Propagate password rejection or MFA-required errors without trying a different grant.
3. Add public constructor examples plus test-tenant profile factories for browser, device, supplied-password and inline-password sign-in. Document registration, callback URI, MFA and policy requirements.
4. Implement the named verification tests below, plus a selectable integration-only profile factory under the proposed tests/integration/authprofiles directory. Document the protected local configuration required by each factory. Expose only credential-safe observations.

### Out of scope

WAM platform selection belongs to AUTH-02.

### Notes for the implementer

The CORE-01 contract is `auth.Provider.AcquireToken(context.Context, TokenRequest) (Token, error)`. Its binding distinguishes tenant, cloud, identity, mode and customer context. Each request supplies the resource audience and scope. Exercise this interface through public construction wherever the feature is selected.

## Acceptance criteria

- [ ] Caller inputs reach the intended flow.
- [ ] Cancellation, denied consent and rejected password terminate without a token or credential leakage.

## Verification

1. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestDelegatedFlowSelection$'`. Use fake authorization endpoints and verify the S256 challenge against the submitted verifier and assert the actual listener socket is bound exclusively to a loopback address and record the callback host, redirect URI, selected account hint and requested audience. Verify device challenge delivery and successful polling. Verify explicit password and inline-supplier variants use the same credential path exactly once. Require the named test to execute and pass on its applicable host.
2. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestDelegatedFlowFailure$'`. Submit a mismatched or reused state and require zero code exchanges. Cancel an open browser flow and verify the listener closes. Inject a cancelled device context, denied browser consent and password interaction-required response. Assert errors retain the failure category, polling stops, no fallback grant starts, and sentinel password/device secrets are absent from diagnostics. Require the named test to execute and pass on its applicable host.

**Tenant evidence handoff.** EPIC-AUTH owns integrated command authorization after the provider and PILOT-02 merge. Using a lab-authorized mailbox in `EXO_PILOT_MAILBOX`, select each profile with `EXO_PILOT_AUTH_PROFILE` and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v`. Use profile names browser, device, password and inline-password. For interactive MFA, complete the tenant challenge. Record password-policy rejection separately from positive evidence. Attach the redacted evidence to EPIC-AUTH by mode, platform, cloud, route and command.

## Dependencies

Direct blocker — [CORE-01](CORE-01.md) supplies the credential/session contract carrying the home tenant, audience, scope and account binding.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Delegated cancellation and policy failures must remain visible to the caller. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [Microsoft identity device flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-device-code) · [Username/password constraints](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth-ropc)

## Planning

Milestone **Exchange authentication parity**. Priority **P1**. Component **authentication**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Check the current default branch before implementation. Assign an SDK engineer familiar with OAuth and the target platform. Suggested PR title `feat(auth): acquire delegated browser, device and password credentials`.

## Architecture decision alignment

Use a client-owned session, explicit credential choice and per-resource binding as agreed in [INDEX](INDEX.md). Attach a compilable public example to the provider's package. Delegated cancellation and policy failures must remain visible to the caller.
