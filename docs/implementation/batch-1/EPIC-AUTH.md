<!-- weave-backlog:exchangeonline:v1:EPIC-AUTH -->
Backlog ID `EPIC-AUTH` · [INDEX](INDEX.md) · Base `main@20b384ca8678fee58c21e4146036cb1df002a6d2`

## Outcome

Exchange administrators can use each applicable credential mode exposed by Connect-ExchangeOnline. The support matrix distinguishes token acquisition, authorized command execution and service restrictions for each platform and environment.

## Agreed behavior

The Go session selects an explicit provider and binds tokens to authority, tenant, identity, customer and resource. Windows interactive authentication exercises the native broker. Certificate-store authentication supports signing with an eligible non-exportable key. Tenant access uses the grant and RBAC permissions required for that specific route. The project’s dedicated tenant provides the worldwide starting point. [Connect-ExchangeOnline](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps) · [Exchange app-only requirements](https://learn.microsoft.com/en-us/powershell/exchange/app-only-auth-powershell-v2?view=exchange-ps)

## Implementation tickets

- [ ] [AUTH-01](AUTH-01.md) · authentication · P1 · Acquire delegated browser, device and password credentials.
- [ ] [AUTH-02](AUTH-02.md) · authentication · P1 · Sign in through Windows WAM.
- [ ] [AUTH-03](AUTH-03.md) · authentication · P1 · Authenticate with application certificates and Windows thumbprints.
- [ ] [AUTH-04](AUTH-04.md) · authentication · P1 · Authenticate with Azure managed identities.
- [ ] [AUTH-05](AUTH-05.md) · authentication · P0 · Bind external tokens and renewable providers.
- [ ] [AUTH-06](AUTH-06.md) · authentication · P1 · Resolve Exchange cloud and delegated customer contexts.

## Epic acceptance

- [ ] On each eligible host the maintainer runs the PILOT-02 live harness, selecting a provider with `EXO_PILOT_AUTH_PROFILE` and a designated mailbox in `EXO_PILOT_MAILBOX`. Run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v` for browser, device, password, inline-password, wam, windows-browser, certificate-signer, certificate-pfx, certificate-store, managed-system, managed-user, static-token and renewable-provider. Record mode, platform, cloud, route, token acquisition, read result, stable identifier agreement with PowerShell and any RBAC restriction. Qualify each named mode with its documented tenant and platform prerequisites.
- [ ] Run the same read for each service-supported cloud and for an authorized delegated-customer context. Compare with Connect-ExchangeOnline 3.11.1 under an equivalent identity. Repeat with a designated read-denied identity and EXO_PILOT_EXPECT_DENIAL=true. Require successful acquisition and a typed Exchange authorization denial on the intended target, including service errors inside a successful HTTP response. Treat setup, reference and transport failures as failures of the test. Retired services and unsupported combinations carry source citations. A commercially verified mode does not mark sovereign environments verified.
- [ ] The maintainer signs off the checked-in acceptance matrix and redacted results. A positive token result accompanied by an Exchange authorization failure records two separate outcomes. Unavailable hardware, missing national tenants, unresolved broker integration and unverified grants remain open rows. These prerequisites can hold the authentication milestone while usable pilot reads ship.

## Planning

**Exchange authentication parity**, **P1**. All six child tickets supply implementation contracts and tests. PILOT-02 supplies the post-merge mailbox harness consumed by the epic. Execution proceeds from CORE-01 independently of Exchange inventory capture. The maintainer provisions tenant grants, interactive accounts, Windows and Azure test hosts, allowed customer contexts and disposable test mailbox identity for live reads.

## Architecture decision alignment

Follow the scope and session architecture in [INDEX](INDEX.md). Keep provider configuration independent of the resource registry. Exercise the real Exchange route for authorization claims and retain documented cloud and credential restrictions. [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)
