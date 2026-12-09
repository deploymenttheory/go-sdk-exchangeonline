<!-- weave-backlog:exchangeonline:v1:GEN-02 -->
Backlog ID `GEN-02` · Epic EPIC-GEN · Product baseline INDEX

## Outcome

Make the first usable SDK milestone and the second backlog batch auditable. Produce a public-registry release proof, a reviewed drift report and a complete assignment of inventory rows.

## Implementation

**Needs the maintainer.** After merge, supply the authorized read profiles and the disposable mailbox already used for the pilots. Approve any subsequent GitHub batch publication after reviewing its exact scope and dependency set.

### Read first

Recheck the template and SDK layout at the start against the default branch. The [base tree](https://github.com/deploymenttheory/go-sdk-exchangeonline/tree/20b384ca8678fee58c21e4146036cb1df002a6d2) has Go lint configuration but no Go module or SDK. Paths and test names below are proposed. GEN-01 supplies the generated registry and index. REF-02 supplies versioned inventory. Use the [Gallery version history](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1) for explicit module comparisons.

### Changes

1. Add release checks under `internal/cmd/exogen` and a fixture-only CI job. Compare normalized command identity, parameter sets, parameter properties and platform/workload applicability between two versioned snapshots. Accept a separately downloaded version as an explicit comparison input. Report additions, removals and changes without silently changing the pinned baseline or implemented coverage.
2. Produce a batch 2 planning manifest grouped by resource family, with explicit command and parameter-set memberships. For each command and parameter set, partition the observed parameters, compatible combinations and property projections into the proven pilot slice and its residual scope. Assign every residual slice to a named implementation/investigation task or evidenced exclusion. Preserve a residual task for untested combinations even when each constituent parameter has individual evidence. Preserve pending auth/role/cloud/route evidence separately. Reject duplicated coverage or falsely complete partial pilots. Hand this manifest to the agreed ticket publication workflow for full issue drafting, dependency review and separate approval.
3. Extend PILOT-02’s oracle-mailbox.ps1 with an explicit PublicRegistryReads comparison mode. In the active 3.11.1 reference session bind both Get-Mailbox and Get-EXOMailbox results to one fresh private oracle artifact using the same run ID, selected immutable mailbox identity, tenant and profile checks. Require exactly one result from each command; reject stale, duplicate or missing rows or mismatched identity. Create a live test using only ordinary public construction and client.ExchangeOnline registry methods to run ordinary and optimized mailbox reads against the same mailbox and pinned reference. Publish a sanitized pilot coverage table linking accepted-domain, both mailbox reads and write/restore evidence. Date/source the auth coverage matrix and carry unverified modes forward even when both reads pass.

### Out of scope

Batch 2 implementation and publication have their own review. EPIC-AUTH owns the full authentication matrix.

### Notes for the implementer

Pin the module separately from the observed tenant command inventory. A changed role or tenant cannot on its own demonstrate a module release regression.

## Acceptance criteria

- [ ] A fixture catalogue change reports correct additions, removals and parameter changes and leaves the reference snapshot intact.
- [ ] Release checks account for every reconciled row exactly once at the supported granularity and reject false whole-command or platform parity.
- [ ] (After merge, maintainer) A Go caller can use both mailbox reads via the generated registry and obtain the matching PowerShell projection. The coverage report links all four pilot results, including a restored write.

## Verification

1. Run `go test ./internal/cmd/exogen -run '^TestCatalogueDiff$' -count=1 -v`. Compare shuffled identical inputs, then compare a fixture adding and removing commands and changing a parameter type. Check exact categorized diff and input file hashes.
2. Run `go test ./internal/cmd/exogen -run '^TestBatchTwoCoverage$' -count=1 -v`. Validate the real inventory and inject orphan, duplicate, unsupported auth claim and partial-command-complete fixtures. For Set-Mailbox, verify that Identity plus CustomAttribute15 mapped to the pilot still leaves every other observed parameter and unproven combination assigned to named residual work. Remove a residual mapping and require failure. Remove only a required combination mapping while retaining all individual parameters and require failure. Require one specific failure for each negative case.
3. In the verified PowerShell session run `& ./tests/integration/pilot/oracle-mailbox.ps1 -Mode PublicRegistryReads` with fresh EXO_PILOT_RUN_ID, private EXO_PILOT_ORACLE_FILE and designated EXO_PILOT_MAILBOX. Then run `go test -tags=integration ./tests/integration/pilot -run '^TestLivePublicRegistryMailboxReads$' -count=1 -v` with the same settings and compare the documented fields with both pinned PowerShell commands. Emit sanitized PASS per operation and use the release check `go test ./internal/cmd/exogen -run ^TestPilotEvidenceIndex$ -count=1 -v` on the release bundle to require all four evidence links and a restored write outcome.

## Dependencies

Direct blockers

- GEN-01 — The release gate exercises the committed, generated public methods and coverage index. The pilot and inventory evidence is supplied through this dependency.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Treat live evidence as scoped to its credential, platform, cloud and parameter subset. Full parity remains a batch 2 delivery gate. Source: INDEX, release and drift verification.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **verification**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The INDEX pilot gate requires the evidence specified above. Suggested implementer is a Go SDK engineer with code generation and conformance testing experience.

Suggested PR title `test(release): verify the native pilot and catalogue coverage`.

## Architecture decision alignment

INDEX records the agreed architecture. Treat live evidence as scoped to its credential, platform, cloud and parameter subset. Full parity remains a batch 2 delivery gate. Source: INDEX, release and drift verification.
