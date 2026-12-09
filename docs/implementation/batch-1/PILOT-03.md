<!-- weave-backlog:exchangeonline:v1:PILOT-03 -->
Backlog ID `PILOT-03` · Epic EPIC-PILOT · Product baseline INDEX

## Outcome

Read the same kind of tenant mailbox using the optimized Get-EXOMailbox path and demonstrate which default and explicitly requested properties reach Go.

## Implementation

**Needs the maintainer.** Before the live proof, supply a disposable mailbox and an identity authorized for Get-EXOMailbox in the test organization, with a corresponding module-compatible access token.

### Read first

Recheck the template and SDK layout at the start against the default branch. The [base tree](https://github.com/deploymenttheory/go-sdk-exchangeonline/tree/20b384ca8678fee58c21e4146036cb1df002a6d2) has Go lint configuration but no Go module or SDK. Paths and test names below are proposed. [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1) ships a compiled optimized command. Microsoft documents the [Minimum, AddressList and Archive sets](https://learn.microsoft.com/en-us/powershell/exchange/cmdlet-property-sets?view=exchange-ps#get-exomailbox-property-sets). HiddenFromAddressListsEnabled belongs to AddressList and falls outside both Minimum and Archive.

### Changes

1. Use the same EXO_PILOT_MAILBOX identity as PILOT-02. Observe three optimized calls: Identity alone, Identity with Properties HiddenFromAddressListsEnabled, and Identity with that explicit scalar plus PropertySets Archive. Confirm the scalar is absent from the observed default projection and present in both selected projections; assert ArchiveStatus is selected only by the combined call. Record verified route, query, anchor, property-name expansion and projection in REF-02 evidence. Record any advertised properties missing from the lab response without manufacturing values.
2. Add the internal optimized read and property-selection types in `exchangeonline/internal/protocol/optimized`. Preserve identity, missing, null and projected values during comparison. Add sanitized default, explicit-only and combined projection fixtures plus an unknown-property failure fixture with the observed error semantics.
3. Add a live paired comparison under `tests/integration/pilot`. For each selection compare the native and module output using canonical property names and normalized stable scalar values, documenting any ignored client presentation fields.

Bridge the live harness to the adapter in a dedicated `exchangeonline/pilot_optimized_3.go` file guarded by `//go:build integration`. In the client-owning package expose the integration-only `PilotEXOMailbox` probe using the configured session and projection fields accessible to callers. The external harness imports `exchangeonline` and invokes this probe. Ordinary builds omit the bridge. Confirm both builds with `go build ./...` and `go test -tags=integration ./tests/integration/pilot -run "^$"`.

### Out of scope

Other optimized cmdlets and property sets belong to batch 2. PILOT-02 owns the ordinary command and GEN-01 owns public bindings.

### Notes for the implementer

The module may expose an empty archive value on a mailbox without an archive. Compare the presence and value separately. Some PowerShell properties are formatting conveniences, so document the projection used for proof.

## Acceptance criteria

- [ ] Fixture default, explicit-only and combined calls select the observed route and return each requested field with presence preserved. Unsupported property requests follow the observed failure contract.
- [ ] (After merge, maintainer) The default, explicit-only and combined SDK calls match their respective PowerShell projections on the same test mailbox.

## Verification

1. Run `go test ./exchangeonline/internal/protocol/optimized -run '^TestEXOMailboxProjection$' -count=1 -v`. Replay default, explicit-only, combined and invalid-property fixtures, assert wire selection, stable fields, absent versus null, and the error for a rejected selection.
2. Run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveEXOMailboxProjection$' -count=1 -v` with the chosen module-compatible identity. Invoke the pinned Get-EXOMailbox -Identity on EXO_PILOT_MAILBOX first, then with -Properties HiddenFromAddressListsEnabled, then with both -Properties HiddenFromAddressListsEnabled and -PropertySets Archive. Compare the scalar and ArchiveStatus presence/value for each projection and report only the three comparison outcomes. Fail on a missing reference or mismatch.

## Dependencies

Direct blockers

- REF-02 — Supplies connected parameter metadata and the catalogue keys that this route evidence qualifies.
- CORE-02 — Supplies the configured Resty executor and request policy consumed by this adapter.
- AUTH-05 — Supplies the audience-bound external token/provider path used for the first live run.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Only a contract demonstrated on the optimized operation qualifies optimized property sets for generation. Source: INDEX, protocol pilots.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **protocol**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The INDEX pilot gate requires the evidence specified above. Suggested implementer is a Go SDK engineer with Exchange protocol and tenant lab experience.

Suggested PR title `feat(mailboxes): read optimized mailbox projections`.

## Architecture decision alignment

INDEX records the agreed architecture. Only a contract demonstrated on the optimized operation qualifies optimized property sets for generation. Source: INDEX, protocol pilots.
