<!-- weave-backlog:exchangeonline:v1:REF-02 -->
Backlog ID `REF-02` · Epic EPIC-REF · Product baseline INDEX

## Outcome

Deliver the reviewed union of Exchange command and parameter-set observations, named documentation candidates and explicit scope decisions in catalogue/exchange.json. Resource tickets and the generator consume this file.

## Implementation

**Needs the maintainer.** Provide an Exchange-enabled test tenant, a delegated user, an application with Exchange RBAC and a PowerShell 7.6 or newer host for the pwsh capture. Perform each capture on the approved host after the capture harness merges.

### Read first

Recheck the named sources against the current default branch before editing. The base is `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Report any material change on this issue. Use REF-01 static.json and its lock. The [Exchange PowerShell index](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/?view=exchange-ps) mixes cloud, server and compliance commands. The deployed client determines which commands a principal sees on connecting.

### Changes

1. Create `tools/reference/capture.ps1`. Require a fresh PowerShell process, a 3.11.1 import and an Exchange-only connection. Accept a local connection scriptblock so users can supply their approved interactive or app-only method without embedding credentials. Snapshot command provenance before and after connect, include generated module commands, aliases and packaged exports, and suppress unrelated modules. Record parameter sets, types, switches, mandatory/position/pipeline attributes, cloud, credential class, role profile, non-identifying license profile (or explicit unknown) and session kind. Disconnect in finally. Output only allowlisted metadata using aliases for tenants and principals.
2. Create `tools/reference/reconcile.py`. Merge sanitized observations, pinned static input and a dated, hashed candidate list from Microsoft Learn. For each command and parameter-set variant retain evidence and disposition (observed, documented candidate, unresolved or excluded with reason and source). Track Go analogues for session and shell features and distinguish separate connector-only operations, shared commands and on-premises-only parameters. Record service family, applicable roles/clouds, evidence gaps and route status. Deduplicate by name without collapsing source-specific parameter sets.
3. Create deterministic `catalogue/exchange.json` and publish the schema for GEN-01. Add representative offline snapshots with disjoint role surfaces, aliases, EXO/classic mailbox variants and an exclusion with provenance. Add a `--check` mode to validate and reproduce the catalogue from committed sanitized inputs. Publish the operator instructions for the live captures, including environment setup and the disposable staging location for review before committing.

### Out of scope

Operational route proof belongs to EPIC-PILOT. Commands exclusive to Purview, Defender or on-premises are recorded as exclusions.

### Notes for the implementer

A single administrator may lack a command or a parameter. A missing observation is an open question, and a module name or name prefix alone cannot establish product scope.

## Acceptance criteria

- [ ] Offline reconciliation retains observed role differences, aliases and parameter-set differences, preserves documented-only candidates and gives each exclusion a source.
- [ ] (After merge, maintainer) Delegated and app-only captures from the dedicated tenant reconcile into a sanitized reproducible catalogue, with explicit gaps for untested roles/clouds.

## Verification

Add these proof entry points as part of this ticket. Attach their results to the PR, with the named live proof attached to the issue when applicable.

1. Run `python3 -m unittest discover -s tools/reference -p test_reconcile.py`. Prove union semantics with one command visible only to the second identity, one overlapping command whose parameters differ, two separate mailbox commands, a documentation-only command, an alias with its canonical target and source, and differing or unknown license profiles. Reject exclusions missing a source and fixture captures containing a seeded tenant identifier.
2. In separate clean PowerShell 7.6+ `pwsh -NoProfile` processes set `$connect` to a local scriptblock that runs the approved pinned Connect-ExchangeOnline flow. Create an operator-owned staging directory outside Git and bind its path to $stage. Run `./tools/reference/capture.ps1 -Connect $connect -Profile delegated -Output (Join-Path $stage delegated.json)` and repeat with the application flow, profile `app` and output `(Join-Path $stage app.json)`. Require the script to assert the expected identity class and verify both generated-module provenance and packaged commands. After reviewing both staged files for identifying data, promote only the approved copies to catalogue/observations/delegated.json and catalogue/observations/app.json. Regenerate with `python3 tools/reference/reconcile.py`, then run `python3 tools/reference/reconcile.py --check`. Require both profile observations and zero unexplained dropped source rows.

## Dependencies

Direct blocker **REF-01** supplies verified static declarations and the package lock required for attribution.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Inventory availability by identity and parameter set. Preserve evidence for disagreement between the module and documentation.

## Planning

Milestone **Reference inventory**. Priority **P0**. Scope owner **Reference engineer**. The INDEX decision on catalogue evidence assigns this contract to REF-02 at `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Suggested PR title `feat(reference): reconcile connected Exchange command inventories`.

## Architecture decision alignment

Inventory availability by identity and parameter set. Preserve evidence for disagreement between the module and documentation. The agreed product baseline INDEX records this decision. The base tree contains no product ADR.
