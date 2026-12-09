<!-- weave-backlog:exchangeonline:v1:GEN-01 -->
Backlog ID `GEN-01` · Epic EPIC-GEN · Product baseline INDEX

## Outcome

Generate committed typed Go bindings for the verified command and parameter subsets, compose them into client.ExchangeOnline, and link each binding to a public example.

## Implementation

**Needs the maintainer.** None for offline implementation. Pilot evidence and fixture access come from the prerequisite tickets.

### Read first

Recheck the template and SDK layout at the start against the default branch. The [base tree](https://github.com/deploymenttheory/go-sdk-exchangeonline/tree/20b384ca8678fee58c21e4146036cb1df002a6d2) has Go lint configuration but no Go module or SDK. Paths and test names below are proposed. The [Teams service registry](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/teams_admin_api/services.go) shows how resource services share a session. REF-02 keys and the pilot fixtures describe the verified command contracts.

### Changes

1. Add a Go generator under `internal/cmd/exogen` consuming a reviewed mapping for the four pilot commands. Key entries by command and parameter set, attach the verified properties/parameters, backend, evidence, adapter and Go name, and retain the remaining catalogue entries with explicit disposition. Fail on collisions, missing evidence or missing adapter for a row marked implemented.
2. Emit formatted, deterministic Go with a generated-file notice, scoped typed request/response types and context-aware methods. Expose Mailboxes.Get, Mailboxes.GetEXO, Mailboxes.Set and AcceptedDomains.Get under client.ExchangeOnline, delegating to the named internal pilot adapters. Preserve zero, absent and clear where the operation permits them. Put generation behind go generate ./... without a network dependency.
3. Add runnable offline Go examples for every pilot method and client construction. Use a configured fake transport with synthetic values, and import public packages only. Generate a command/parameter-set index pointing to the methods and examples. Make generation repeatable on a clean checkout.

### Out of scope

Unverified commands and parameter sets stay in the reviewed inventory for batch 2. PILOT tickets own protocol behavior.

### Notes for the implementer

Keep the generated API in regular Go packages so godoc, editors and callers can find services and examples. Do not treat a partial pilot projection as a completed command.

## Acceptance criteria

- [ ] Regeneration from the committed mapping reproduces the same tracked bindings and index; invalid implemented mappings fail with a row identifier.
- [ ] The public registry runs all four typed operations with their respective adapters and distinguishes omitted, clear and explicit values where applicable.
- [ ] Every pilot method has a runnable example and a catalogue link identifying the verified subset.

## Verification

1. Run `go generate ./...` twice on a clean implementation checkout and require `git status --porcelain=v1 --untracked-files=all` to print nothing after each, covering tracked changes and newly created untracked outputs in the clean checkout. Run `go test ./internal/cmd/exogen -run '^TestMappingValidation$' -count=1 -v` against duplicate Go names, an unverified implemented row and a missing adapter. Require a row-specific error for each.
2. Run `go test ./exchangeonline/... -run '^TestGeneratedPilotBindings$' -count=1 -v` through client.ExchangeOnline with the adapter fixtures and assert the selected route, returned projection and payload presence for every operation.
3. Run `go test ./... -run '^Example' -count=1 -v` and require execution and expected output for all four methods and construction. Run `go test ./internal/cmd/exogen -run '^TestPilotExampleIndex$' -count=1 -v` and require each implemented row to resolve to its example and parameter subset.

## Dependencies

Direct blockers

- PILOT-01 — Provides the accepted-domain adapter and verified public subset.
- PILOT-03 — Provides the optimized read and projection contract.
- PILOT-04 — Provides the verified command write binding and read-back behavior. PILOT-02 supplies the ordinary mailbox read through this dependency.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Generate ordinary typed Go around verified, handwritten route adapters. Source: INDEX, typed services and examples.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **generation**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The INDEX pilot gate requires the evidence specified above. Suggested implementer is a Go SDK engineer with code generation and conformance testing experience.

Suggested PR title `feat(services): generate typed Exchange pilot services`.

## Architecture decision alignment

INDEX records the agreed architecture. Generate ordinary typed Go around verified, handwritten route adapters. Source: INDEX, typed services and examples.
