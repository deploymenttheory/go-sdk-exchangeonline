# Exchange Online SDK research and implementation plan

**Decision, 8 December 2026.** Build a native Go library for the administration surface exposed by a normal Exchange Online PowerShell connection. Users configure one client and call typed Exchange services. PowerShell is required for reference captures and comparison tests only. Start with a working mailbox pilot and use a reconciled command catalogue to scope the rest of the services. [Batch 1 publication preview](batch-1/README.md)

## What the package establishes

The research reference is Microsoft’s **ExchangeOnlineManagement 3.11.1 GA**, published 11 November 2026. The raw NuGet archive contains 118 entries and has SHA-256 `0b412656b758d8ea57978af3ea6cd28db8443318c86cf52375545d4341e97591`. For an independent inspection, download the versioned package and compare its digest before opening the manifest. [Gallery release](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1) · [Versioned download](https://www.powershellgallery.com/api/v2/package/ExchangeOnlineManagement/3.11.1)

```sh
curl -fsSL https://www.powershellgallery.com/api/v2/package/ExchangeOnlineManagement/3.11.1 -o ExchangeOnlineManagement.3.11.1.nupkg
shasum -a 256 ExchangeOnlineManagement.3.11.1.nupkg
unzip -Z1 ExchangeOnlineManagement.3.11.1.nupkg
```

| Source inside the archive | Observed behavior | SDK consequence |
|---|---|---|
| `ExchangeOnlineManagement.psd1` | Four exported connection functions and 33 compiled cmdlets. Nine of the compiled commands are optimized Get-EXO reads. The remainder include session information and Viva, MyAnalytics, briefing and Workforce Insights commands. | Seed the catalogue with every export and classify each command by connection and service behavior. |
| `en-US` MAML help | The three files contain 3, 1 and 31 command records. The manifest also lists Connect-DefenderForOffice365 and Get-VivaFeatureCategory, which lack corresponding packaged help records. | Preserve commands without packaged help and reconcile parameters using other evidence. |
| `netCore/ExchangeOnlineManagement.psm1` and the Desktop variant | The connection creates a context and calls New-EXOModule. Credential parameters also come from dynamic parameter definitions. | Inventory before and after connecting, including command origin, parameter sets and parameter availability for the actual principal. |
| Connect-IPPSSession / Connect-DefenderForOffice365 wrappers | The former defaults to ps.compliance.protection.outlook.com and the latter to ps.protection.outlook.com with the MDO workload selector. Both reuse connection machinery. | Exclude commands exclusive to those connections. Overlapping commands actually exposed on the Exchange connection stay eligible. |
| `Microsoft.Exchange.Management.AdminApiProvider.dll` metadata | Contains a CmdletInfo entity, InvokeCommand action taking CmdletInput, OData paging preferences and continuation handling. | Use the evidence to design a compatibility adapter. Establish the actual route, parameters, permissions and response using the authorized tenant before generating methods. |

The Microsoft Learn module index yielded 1,438 distinct linked command names in the inspected HTML. Among the descriptions, 402 explicitly said on-premises only and 198 explicitly said Security & Compliance only. Other descriptions contain different wording for similar restrictions. These are observed counts for particular descriptions. The full in-scope command count still depends on connected evidence and reconciliation across RBAC, licenses and cloud. Even Get-Mailbox includes parameters available only in particular environments. [Command index](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/?view=exchange-ps) · [Get-Mailbox](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-mailbox?view=exchange-ps) · [Exchange permissions](https://learn.microsoft.com/en-us/powershell/exchange/find-exchange-cmdlet-permissions?view=exchange-ps)

## Native execution and service design

Microsoft documents a public Admin API with six resource families and limited cmdlet and parameter support. The public route and module-compatible routes have different permission contracts. The public API authentication reference names Exchange.AdminAPI.Manage for delegated access and Exchange.AdminAPI.ManageAsApp for app-only access. PowerShell app-only uses Exchange.ManageAsApp. A token or grant working on one path proves only that path. Choose the route per supported parameter set and record its authority, audience, grant, RBAC and evidence. Preserve the distinction between optimized reads and ordinary module commands. [Admin API overview](https://learn.microsoft.com/en-us/exchange/reference/admin-api-overview) · [Admin API authorization](https://learn.microsoft.com/en-us/exchange/reference/admin-api-authentication) · [PowerShell app-only permissions and exceptions](https://learn.microsoft.com/en-us/powershell/exchange/app-only-auth-powershell-v2?view=exchange-ps)

Follow the pinned Teams SDK's explicit and environment-based constructors, functional options, session-owned state, typed service registries and examples. The reference pins Resty v2.17.2. One shared Exchange transport accepts an injected HTTP client, honors context cancellation, and applies timeout, proxy, TLS, throttling, logging and tracing policies. Mark replay safety per operation. Expose the typed registry as Client.ExchangeOnline. Keep wire adapters internal so a verified service route can change without forcing a new caller interface. [Reference client](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/client.go) · [Service registry](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/teams_admin_api/services.go) · [Dependency baseline](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/go.mod)

Generate committed Go services from reviewed command and parameter metadata. Preserve parameter-set membership, identities, filters, property selection, switches, omitted and explicit zero values, clearing semantics, continuation, result limits, warnings and partial failure. Translate session lifecycle and WhatIf behavior explicitly. Catalogue shell formatting and command prefixes as shell concerns. Handwrite adapters wherever the common model loses observable behavior. Ship a runnable client construction example, authentication examples and service-level examples that compile. Link cmdlet names to public methods and examples.

## Authentication matrix

| Method or context | Delivery evidence |
|---|---|
| Interactive delegated user, optional UPN hint, browser with MFA, device code | Exercise browser and device flows individually. Confirm a command under the signed-in identity and cancellation when interaction stops. |
| Credentials and inline credential input | Preserve noninteractive versus prompted input and enforce tenant restrictions. Record MFA or conditional-access rejection without falling back to another flow. |
| Windows Web Account Manager and DisableWAM | Verify actual broker interaction, selected account and explicit bypass on Windows. The Go MSAL broker feature request remains open. An unavailable broker implementation leaves this parity item open. |
| Application certificate | Cover an in-memory certificate with signer, protected certificate file, and Windows store lookup by thumbprint. On Windows prove signing with a non-exportable key. |
| Managed identity | Prove system-assigned and user-assigned identities independently on eligible Azure compute. |
| External access token and token provider | Bind tokens to the identity, tenant and resource. Handle expiration, refresh and cancellation. Fixed tokens cannot refresh themselves. |
| Delegated customer organization and national clouds | Distinguish consent and RBAC from the credential mechanism. Resolve resource host, authority, token audience and customer routing independently. Exercise worldwide/GCC, GCC High, DoD and China where suitable tenants exist. Record legacy Germany and its retired cloud separately. |

Sources for the matrix are Microsoft's [connection reference](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps), [managed identity guidance](https://learn.microsoft.com/en-us/powershell/exchange/connect-exo-powershell-managed-identity?view=exchange-ps), [WAM guidance](https://learn.microsoft.com/en-us/troubleshoot/exchange/administration/wam-integration-issues), [national clouds reference](https://learn.microsoft.com/en-us/entra/identity-platform/msal-national-cloud) and [Go MSAL WAM tracking issue](https://github.com/AzureAD/microsoft-authentication-library-for-go/issues/243).

## Delivery and acceptance

1. **Inventory and session contracts.** Pin upstream inputs and record the role-aware, tenant-observed catalogue alongside documented candidates. Establish the client and token-provider seam in parallel. Record unresolved applicability and missing environments visibly.
2. **Native pilot.** Compare Get-AcceptedDomain, Get-Mailbox and Get-EXOMailbox with the module. Use an authorized disposable mailbox for a Set-Mailbox change, independent read-back and restoration. Exercise failures, paging and retry boundaries using offline fixtures. Capture sanitized evidence for each backend.
3. **Generate the public pilot.** Demonstrate both mailbox reads through typed services. Compile the examples and prove deterministic generation. Keep approved tenant tests separately invocable. Publish a command-to-method coverage report.
4. **Expand from the catalogue.** Draft the second batch by exact command and parameter set, with one owning family and a named investigation ticket for each unresolved row. Include resource examples, release checks and upstream drift handling. Full parity requires command, parameter and authentication evidence. Environment-specific missing evidence stays visible.

At drafting time the repository is a template with GitHub workflows. The lint workflow references a future go.mod. There is no existing SDK or test harness at the baseline. Batch 1 describes future tests and records which ones need a tenant, a Windows host, a managed identity or a delegated customer environment. A dedicated tenant was confirmed during planning. No tenant authentication or writes were performed as part of this research.
