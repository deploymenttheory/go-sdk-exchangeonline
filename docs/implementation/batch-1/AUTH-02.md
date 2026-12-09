<!-- weave-backlog:exchangeonline:v1:AUTH-02 -->
Backlog ID `AUTH-02` · [EPIC-AUTH](EPIC-AUTH.md) · [INDEX](INDEX.md)

## Outcome

Use Windows Web Account Manager for delegated sign-in, with explicit broker disablement selecting browser login.

## Implementation

**Needs the maintainer.** Provide a Windows host with an interactive desktop, registered redirect URI for the public client, consented account and a PowerShell 3.11.1 module baseline. Perform user interaction when running the live comparison.

### Read first

The base repository is a template. Every Go path named below is planned. Recheck the base inventory against current main before editing. Read the connection parameters and mode restrictions, then recheck them against the pinned package. [Microsoft WAM guidance](https://learn.microsoft.com/en-us/troubleshoot/exchange/administration/wam-integration-issues) · [MSAL Go broker tracking](https://github.com/AzureAD/microsoft-authentication-library-for-go/issues/243) · [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

### Changes

1. First prove Exchange token acquisition from a registered desktop client with a parent HWND on an interactive Windows host at build 20348 or later, the documented minimum for this interop. Use the WebAuthenticationCoreManager activation factory and IWebAuthenticationCoreManagerInterop.RequestTokenForWindowAsync via Go Windows interop. Record the tested OS build, parent window owner and broker redirect URI registration. A failed feasibility proof keeps the production adapter pending. [Win32 WAM interop](https://learn.microsoft.com/en-us/windows/win32/api/webauthenticationcoremanagerinterop/nn-webauthenticationcoremanagerinterop-iwebauthenticationcoremanagerinterop). Then implement the Windows-only adapter under exchangeonline/auth, with an injected broker boundary for offline tests. Record the chosen native API, app registration and host prerequisites. Use a separate build-tagged implementation for other platforms. The SDK must run without PowerShell or the EXO module.
2. Select the broker for normal interactive Windows authentication. Route explicit DisableWAM to the AUTH-01 browser provider. Surface broker cancellation, unavailable host and policy errors to the caller. Keep the ticket open if the native broker cannot be demonstrated.
3. Supply positive Windows integration coverage for actual broker acquisition, an example of disabling WAM and profile factories for wam and windows-browser. Capture adapter selection separately from an authorized command result.
4. Implement the named verification tests below, plus a selectable integration-only profile factory under the proposed tests/integration/authprofiles directory. Document the protected local configuration required by each factory. Expose only credential-safe observations.

### Out of scope

Portable browser/device/password acquisition belongs to AUTH-01.

### Notes for the implementer

The CORE-01 contract is `auth.Provider.AcquireToken(context.Context, TokenRequest) (Token, error)`. Its binding distinguishes tenant, cloud, identity, mode and customer context. Each request supplies the resource audience and scope. Exercise this interface through public construction wherever the feature is selected.

## Acceptance criteria

- [ ] Windows defaults to the broker and explicit disablement uses browser sign-in.
- [ ] A real WAM broker returns a bound token on the supported Windows host.

## Verification

1. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestWAMSelection$'`. On Windows inject broker and browser call counters and assert which receives the account hint. Assert broker failure is returned and the browser counter remains zero. On a non-Windows host assert explicit WAM returns platform-unavailable. Require the named test to execute and pass on its applicable host.
2. Add and run `go test -tags=integration -count=1 -v ./exchangeonline/auth -run '^TestWindowsBrokerAcquisition$'`. Run the opt-in test on Windows with the registered client and interactive account. Assert the real native broker completed acquisition for the configured Exchange resource. Report only host kind, adapter name, grant outcome and module version. A mock or browser success cannot satisfy this test. Require the named test to execute and pass on its applicable host.

**Tenant evidence handoff.** EPIC-AUTH owns integrated command authorization after the provider and PILOT-02 merge. Using a lab-authorized mailbox in `EXO_PILOT_MAILBOX`, select each profile with `EXO_PILOT_AUTH_PROFILE` and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v`. Use profiles wam and windows-browser on Windows. Include the sanitized provider selection and compare success or policy denial with the module default and -DisableWAM. Attach the redacted evidence to EPIC-AUTH by mode, platform, cloud, route and command.

## Dependencies

Direct blocker — [AUTH-01](AUTH-01.md) supplies the interactive browser provider for explicit broker disablement.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

The Windows broker must be exercised natively and independently of browser fallback. [Microsoft WAM guidance](https://learn.microsoft.com/en-us/troubleshoot/exchange/administration/wam-integration-issues) · [MSAL Go broker tracking](https://github.com/AzureAD/microsoft-authentication-library-for-go/issues/243) · [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps)

## Planning

Milestone **Exchange authentication parity**. Priority **P1**. Component **authentication**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Check the current default branch before implementation. Assign an SDK engineer familiar with OAuth and the target platform. Suggested PR title `feat(auth): sign in through windows wam`.

## Architecture decision alignment

Use a client-owned session, explicit credential choice and per-resource binding as agreed in [INDEX](INDEX.md). Attach a compilable public example to the provider's package. The Windows broker must be exercised natively and independently of browser fallback.
