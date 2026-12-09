<!-- weave-backlog:exchangeonline:v1:EPIC-REF -->
Backlog ID `EPIC-REF` · Product baseline INDEX · Base `main@20b384ca8678fee58c21e4146036cb1df002a6d2`

## Outcome

A contributor can determine which Exchange PowerShell commands and parameters the SDK must implement, which observations depend on role or environment, and which candidates still need investigation.

## Agreed behavior

Combine packaged declarations, Microsoft Learn candidates and metadata from clean Exchange connections under delegated and application identities. Attribute each datum to its package member, source document or sanitized observation. Preserve ambiguous and conflicting evidence. The base repository contains a template and no catalogue. [PowerShell Gallery baseline](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1)

## Implementation tickets

- [ ] REF-01 — reference data, P0. Pin module and extract static catalogue.
- [ ] REF-02 — tenant discovery, P0. Reconcile connected commands and cloud applicability.

## Epic acceptance

- [ ] The maintainer runs the static and connected reconciliation checks from a clean checkout using the pinned archive and committed sanitized observations. Both commands succeed and the resulting catalogue has one traceable disposition per candidate, including documented but unobserved operations.
- [ ] Trace Get-EXOMailbox and Get-Mailbox from distinct source observations through their parameter sets to distinct output catalogue records. Confirm Connect-DefenderForOffice365 remains visible as a shipped declaration with a separate-connection exclusion. Inspect the seeded restricted-role fixture to confirm it cannot delete the other identity’s observations.

## Planning

Milestone **Reference inventory**. Priority **P0**. The generator, protocol pilots and second ticket batch consume this epic’s evidence. The reference engineer owns reproducibility. The maintainer reviews the live inventory and authorizes only the applicable environments.

## Architecture decision alignment

The native Go runtime is independent of this PowerShell evidence workflow. INDEX defines the agreed product boundary and catalogue-driven generation. No repository product ADR exists at the base revision.
