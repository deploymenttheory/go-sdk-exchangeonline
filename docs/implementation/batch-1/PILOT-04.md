<!-- weave-backlog:exchangeonline:v1:PILOT-04 -->
Backlog ID `PILOT-04` · Epic EPIC-PILOT · Product baseline INDEX

## Outcome

Prove a reversible Set-Mailbox operation on CustomAttribute15 through the module-compatible executor and make recovery possible after interrupted execution.

## Implementation

**Needs the maintainer.** Before any live mutation, dedicate one mailbox exclusively to this test, grant read/write access, confirm the attribute is available for the exercise, and explicitly allow the proposed change/restore cycle. Keep the mailbox isolated until restoration is verified.

### Read first

Recheck the template and SDK layout at the start against the default branch. The [base tree](https://github.com/deploymenttheory/go-sdk-exchangeonline/tree/20b384ca8678fee58c21e4146036cb1df002a6d2) has Go lint configuration but no Go module or SDK. Paths and test names below are proposed. PILOT-02 supplies the identity read, route and warning/error conventions. Check [Set-Mailbox](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/set-mailbox?view=exchange-ps) and the reconciled parameter evidence for CustomAttribute15.

### Changes

1. Add Set-Mailbox Identity plus CustomAttribute15 to the internal command adapter. Verify encoding of a value and clearing against the reference and keep omission distinct. Mark the operation non-replayable. Record the exact verified mutation form in the catalogue.
2. Create an integration test in `tests/integration/pilot` using a disposable mailbox designated by the maintainer. Acquire exclusive lab access before reading its current attribute and stable identity. Reserve a single private local journal by tenant and stable mailbox ID using exclusive creation. Refuse a fresh normal run when an outstanding journal exists for that target, even under a different run ID. Preserve it unchanged with zero writes to Exchange and direct the maintainer to recovery. Persist tenant, stable mailbox ID, original state, run marker and current phase atomically before writing a unique marker. Verify the marker via pinned PowerShell Get-Mailbox. Restore the original value, including an initially unset value, and confirm restoration via PowerShell. Keep raw values and identifiers out of published evidence.
3. Mark the write as potentially dispatched before sending. On interruption reacquire exclusive lab ownership. For every recovery observation validate tenant and stable target identity before branching on values. A stale original after an ambiguous dispatch cannot close the journal: poll with a bounded context until the marker appears or a definitive service result settles whether the write committed. On timeout or uncertain status preserve the journal for restart and keep the mailbox reserved. Record marker observation durably before the single guarded restore. Confirm original state after that observed marker and restore, or after definitive precommit rejection. If there is an unrelated edit, identity mismatch or unresolved restoration response, stop with the journal preserved, no blind replay, and escalate for operator reconciliation. Provide a local recovery entry point using the same guard. Maintain a bounded fresh cleanup context when the caller cancels.

Bridge the live harness to the adapter in a dedicated `exchangeonline/pilot_command_4.go` file guarded by `//go:build integration`. In the client-owning package expose the integration-only `PilotSetMailbox` probe using the configured session and projection fields accessible to callers. The external harness imports `exchangeonline` and invokes this probe. Ordinary builds omit the bridge. Confirm both builds with `go build ./...` and `go test -tags=integration ./tests/integration/pilot -run "^$"`.

### Out of scope

Additional Set-Mailbox fields and command-wide WhatIf equivalence belong to batch 2. GEN-01 owns the public typed pilot method.

### Notes for the implementer

Use only a dedicated operator-approved mailbox with exclusive lab ownership. Keep a private recovery record until restoration is confirmed. Missing approval and target mismatch must stop before the first write.

## Acceptance criteria

- [ ] Tests distinguish omission, value and explicit clear, suppress automatic replay, and allow guarded restore after interruption without overwriting an unrelated edit.
- [ ] (After merge, maintainer) The authorized native mutation is observable through PowerShell and the mailbox returns to its original attribute state.

## Verification

1. Run `go test ./exchangeonline/internal/protocol/command -run '^TestSetMailboxRestore$' -count=1 -v`. Exercise original unset/value, dropped response with initially stale original and a delayed commit after restart, restoration response loss, a fresh run ID against an outstanding journal, changed tenant or mailbox identity, unrelated edit and missing authorization. For the fresh-run case require the journal contents to stay byte-identical and verify zero new writes. Verify exclusive ownership precedes baseline capture; uncertain polls retain the journal; recovery finds the marker, restores once and confirms original state. For mismatch cases assert zero new writes and preserved journal. Inspect exact mutation counts, journal phase and final state.
2. With exclusive access, set the documented live opt-in EXO_PILOT_ALLOW_WRITE=true and run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveSetMailboxRestore$' -count=1 -v`. Require marker observed and original restored. If interrupted, use `go test -tags=integration ./tests/integration/pilot -run '^TestLiveRecoverMailbox$' -count=1 -v` with the same recovery record and confirm the final read. Retain a sanitized outcome and verification time.

## Dependencies

Direct blockers

- PILOT-02 — Supplies the verified module command executor and stable mailbox read-back used before mutation and during recovery.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

An ambiguous result is reconciled by reading the designated mailbox before any corrective write. Source: INDEX, native transport and protocol pilots.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **protocol**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The INDEX pilot gate requires the evidence specified above. Suggested implementer is a Go SDK engineer with Exchange protocol and tenant lab experience.

Suggested PR title `feat(mailboxes): update and restore a mailbox custom attribute`.

## Architecture decision alignment

INDEX records the agreed architecture. An ambiguous result is reconciled by reading the designated mailbox before any corrective write. Source: INDEX, native transport and protocol pilots.
