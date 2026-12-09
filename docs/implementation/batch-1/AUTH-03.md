<!-- weave-backlog:exchangeonline:v1:AUTH-03 -->
Backlog ID `AUTH-03` · [EPIC-AUTH](EPIC-AUTH.md) · [INDEX](INDEX.md)

## Outcome

Authenticate an application with a caller-owned certificate and signer, an encrypted PFX file, or a Windows certificate-store thumbprint. Support signing with a usable non-exportable store key.

## Implementation

**Needs the maintainer.** For live proof register the public cert in Entra, grant the route-specific permission and Exchange reader role, and provision a Windows account with access to a non-exportable private key. Supply encrypted PFX or signer through local host configuration.

### Read first

The base repository is a template. Every Go path named below is planned. Recheck the base inventory against current main before editing. Read the connection parameters and mode restrictions, then recheck them against the pinned package. [App-only Exchange authentication](https://learn.microsoft.com/en-us/powershell/exchange/app-only-auth-powershell-v2?view=exchange-ps) · [Public Admin API authorization](https://learn.microsoft.com/en-us/exchange/reference/admin-api-authentication) · [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

### Changes

1. Add certificate credential constructors in exchangeonline/auth accepting certificate and crypto.Signer, encrypted PFX with password source, or thumbprint. Enforce one input kind and bind tenant/application/resource to each assertion. Read PFX only on acquisition. Use the primary onmicrosoft.com organization for the paired PowerShell app-only run.
2. On Windows resolve a thumbprint to the intended certificate and sign using the associated key handle. Release owned handles and preserve caller-owned signers. Expose a platform error for thumbprint lookup elsewhere. Keep mode-specific errors free of passwords, certificate data and private-key material.
3. Add profile factories and examples for certificate-signer, certificate-pfx and certificate-store. Document the provider’s supported key types and the module versus public API permission and Exchange RBAC requirements.
4. Implement the named verification tests below, plus a selectable integration-only profile factory under the proposed tests/integration/authprofiles directory. Document the protected local configuration required by each factory. Expose only credential-safe observations.

### Out of scope

Public endpoint permission verification for accepted domains belongs to PILOT-01.

### Notes for the implementer

The CORE-01 contract is `auth.Provider.AcquireToken(context.Context, TokenRequest) (Token, error)`. Its binding distinguishes tenant, cloud, identity, mode and customer context. Each request supplies the resource audience and scope. Exercise this interface through public construction wherever the feature is selected.

## Acceptance criteria

- [ ] An in-memory signer and an encrypted PFX both produce valid signed assertions.
- [ ] Thumbprint lookup signs successfully using a non-exportable Windows key.
- [ ] Rejected or mismatched input fails with credential-safe diagnostics.

## Verification

1. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestCertificateAssertions$'`. At a local token endpoint verify assertion signature, application identity, intended endpoint audience and expiry for both input forms. Verify separate Exchange scopes reach the token endpoint. Require the named test to execute and pass on its applicable host.
2. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestWindowsCertificateStore$'`. On a Windows test account create a disposable, non-exportable CSP-backed RSA signing certificate in CurrentUser\My under the test identity. Invoke the real SDK thumbprint path, independently verify the signature with the public cert, then remove the owned disposable certificate and key container in cleanup. Include the host and test result. Require the named test to execute and pass on its applicable host.
3. Add and run `go test -count=1 -v ./exchangeonline/auth -run '^TestCertificateFailures$'`. Use a wrong PFX password, unknown thumbprint, mismatched signer and public cert, and unsupported platform. Assert credential-class errors, absence of sentinel secrets and no token acquisition on input failure. Require the named test to execute and pass on its applicable host.

**Tenant evidence handoff.** EPIC-AUTH owns integrated command authorization after the provider and PILOT-02 merge. Using a lab-authorized mailbox in `EXO_PILOT_MAILBOX`, select each profile with `EXO_PILOT_AUTH_PROFILE` and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v`. Run certificate-signer, certificate-pfx and certificate-store profiles. Confirm the expected disposable mailbox identity matched. Document known service restrictions on app-only commands. Attach the redacted evidence to EPIC-AUTH by mode, platform, cloud, route and command.

## Dependencies

Direct blocker — [CORE-01](CORE-01.md) supplies the session and credential interface defining ownership and the requested cloud, tenant and resource.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

A certificate signature alone proves credential possession. The epic also requires an authorized Exchange read. [App-only Exchange authentication](https://learn.microsoft.com/en-us/powershell/exchange/app-only-auth-powershell-v2?view=exchange-ps) · [Public Admin API authorization](https://learn.microsoft.com/en-us/exchange/reference/admin-api-authentication) · [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps)

## Planning

Milestone **Exchange authentication parity**. Priority **P1**. Component **authentication**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Check the current default branch before implementation. Assign an SDK engineer familiar with OAuth and the target platform. Suggested PR title `feat(auth): authenticate with application certificates and windows thumbprints`.

## Architecture decision alignment

Use a client-owned session, explicit credential choice and per-resource binding as agreed in [INDEX](INDEX.md). Attach a compilable public example to the provider's package. A certificate signature alone proves credential possession. The epic also requires an authorized Exchange read.
