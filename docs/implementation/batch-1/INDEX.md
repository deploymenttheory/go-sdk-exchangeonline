<!-- weave-backlog:exchangeonline:v1:INDEX -->
Backlog ID **INDEX** · deploymenttheory/go-sdk-exchangeonline · main@20b384ca8678fee58c21e4146036cb1df002a6d2

## Purpose and scope

Give Go callers typed access to the operations available through Connect-ExchangeOnline. This is batch 1 of two. Ship the client, authentication implementations, catalogue, route proofs and a generated mailbox pilot. The dedicated tenant will establish the exact membership of subsequent resource-family tickets.

## Product baseline

1. Pin ExchangeOnlineManagement 3.11.1 GA, SHA-256 `0b412656b758d8ea57978af3ea6cd28db8443318c86cf52375545d4341e97591`. The manifest declares four functions and 33 compiled cmdlets. Connected sessions load additional commands. Keep every candidate, its provenance, role-specific availability, parameter sets and disposition. [Upstream package](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)
2. Include commands exposed by a normal Exchange connection, even where their names refer to other products. Commands exclusive to separate Purview and Defender connections, and on-premises-only operations, are outside scope. Preserve documented but unobserved command candidates for investigation. [Module reference](https://learn.microsoft.com/en-us/powershell/exchange/exchange-online-powershell-v2?view=exchange-ps)
3. Implement native Go using typed service registries, a configurable client and Resty v2. Match the source module through authorized differential tests. Use the documented Admin API for parameter sets it can represent and use independently verified module-compatible or optimized routes where required. Track the permission and routing contract of each operation. [Reference client](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/client.go) · [Admin API scope](https://learn.microsoft.com/en-us/exchange/reference/admin-api-overview)
4. Generate committed typed services and an example index from reviewed metadata. Supply handwritten adapters for differences in behavior. Full parity requires evidence for commands, parameter sets and authentication, including platform restrictions. [Connection parameters](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/connect-exchangeonline?view=exchange-ps)

## Glossary and agreed architecture

A **candidate** is a command or parameter that a source identifies. A **connected observation** records its availability for a particular principal, cloud and license context. A **verified operation** has a supported Go entry point and matching behavior proven for its stated route and scope. The **oracle** is the pinned PowerShell module. The **registry** composes typed resource services inside a client instance. Multiple clients may address different customers or clouds. The baseline decisions above govern this greenfield repository.

## Delivery map

| Milestone | Exit evidence | Epics |
|---|---|---|
| Reference inventory | Pinned static evidence, connected catalogue, reconciled differences and explicit unknowns | EPIC-REF |
| Native Exchange pilot | Configurable Resty client, three separately evidenced read paths, reversible write, two public mailbox reads, examples and repeatable code generation | EPIC-CORE, EPIC-PILOT, EPIC-GEN |
| Exchange authentication parity | Auth-mode, cloud and customer-context matrix with authorized command evidence on applicable platforms | EPIC-AUTH |
| Exchange command and authentication parity | Complete second-batch delivery, drift report and verified command, parameter and auth coverage | INDEX stays open through batch 2 |

## Requirement coverage

| Requirement | Owner |
|---|---|
| Package and Learn inventory, provenance, connected discovery, exclusions and role-dependent membership | REF-01, REF-02 |
| Constructor and environment options, injectable HTTP and auth, connection info, disconnect, REST executor, retry and diagnostics | CORE-01, CORE-02 |
| Browser, device code, user hint, interactive and supplied password credentials | AUTH-01 |
| Windows broker/default selection and explicit bypass | AUTH-02 |
| Application certificates, encrypted files, signers and Windows thumbprints | AUTH-03 |
| Both Azure managed identities | AUTH-04 |
| Caller access tokens and refreshable providers | AUTH-05 |
| Delegated customer, cloud authority, host and audience binding | AUTH-06 |
| Public Get-AcceptedDomain, ordinary Get-Mailbox, optimized Get-EXOMailbox, reversible Set-Mailbox | PILOT-01, PILOT-02, PILOT-03, PILOT-04 |
| Typed public operations, compiled examples and command lookup | GEN-01 |
| Pilot acceptance, catalogue coverage, drift, and preparation of named second-batch family issues | GEN-02 |
| All remaining in-scope operations and full release evidence | Batch 2 from the GEN-02 handoff. Each operation and unresolved candidate gets a named owner before batch 2 publication. |

## Shared rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

## Implementing roles

SDK engineers own Go client, credential and generated API changes. Protocol and identity engineers own route and broker verification. Integration maintainers operate live proof environments and approve evidence. Catalogue and release maintainers own the reconciliation, deterministic generator and re-runnable coverage checks.

## What needs the maintainer

| Ticket | Step and timing |
|---|---|
| REF-02 | Supply appropriate EXO test identities, roles and an approved read-only capture window before connected inventory. |
| AUTH-01, AUTH-02 | Provide interactive user, consent, MFA interaction and Windows desktop for broker comparison at acceptance. |
| AUTH-03, AUTH-04 | Grant app-only Exchange access, supply eligible Windows store key and Azure managed-identity hosts at acceptance. |
| AUTH-05, AUTH-06 | Supply valid audience-bound credentials and authorized customer/cloud environments before their live comparisons. |
| PILOT-01, PILOT-02, PILOT-03 | Provide authorized read fixtures and consent for each backend before recording paired PS and Go reads. |
| PILOT-04 | Designate the disposable mailbox and approved attribute, grant a write window and check verified restoration. |
| GEN-02 | Review evidence, identify external coverage gaps and approve the named second-batch preview before publication. |

## Execution conventions

Start REF-01 and CORE-01 independently. Every task receives one native epic parent and native direct blockers. Epics close on integrated acceptance. P0 marks foundation, integrity or delivery gates. P1 marks required feature delivery. For auth onboarding, completing provider implementation enables dependent engineering while EPIC-AUTH owns integrated platform evidence. The Exchange pilot can ship while the broader auth matrix is being validated.
