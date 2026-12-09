<!-- weave-backlog:exchangeonline:v1:PILOT-01 -->
Backlog ID `PILOT-01` · Epic EPIC-PILOT · Product baseline INDEX

## Outcome

Read configured accepted domains using the public Exchange Online Admin API and compare its supported projection to Get-AcceptedDomain in the same test tenant.

## Implementation

**Needs the maintainer.** Before the live proof, supply a dedicated organization eligible for this endpoint with an accepted domain and a delegated user with consent and RBAC for both reads. Supply the Admin API token separately from the PowerShell reference session.

### Read first

Recheck the template and SDK layout at the start against the default branch. The [base tree](https://github.com/deploymenttheory/go-sdk-exchangeonline/tree/20b384ca8678fee58c21e4146036cb1df002a6d2) has Go lint configuration but no Go module or SDK. Paths and test names below are proposed. [AcceptedDomain](https://learn.microsoft.com/en-us/exchange/reference/admin-api-endpoints-accepted-domain) defines the v2.0 POST, supported parameters, routing hint and continuation method. Check the [current permission names](https://learn.microsoft.com/en-us/exchange/reference/admin-api-authentication).

### Changes

1. Create the proposed internal accepted-domain operation in `exchangeonline/internal/protocol/adminapi`. Use CORE-02, a tenant and audience bound to the public API, and an anchor derived for that identity. Build the documented CmdletInput with optional Identity and ResultSize. Implement continuation using the same request body at a validated continuation URL.
2. Add fixture-based request and paging tests and a live test in `tests/integration/pilot`. Compare DomainName and Default for the default, identity, finite and unlimited scenarios in memory, as specified in Verification. Reject a missing DomainName or Default and preserve explicit false. Record sanitized shapes, the source date, auth mode and outcome in the REF-02 evidence entry.

Bridge the live harness to the adapter in a dedicated `exchangeonline/pilot_adminapi_1.go` file guarded by `//go:build integration`. In the client-owning package expose the integration-only `PilotAcceptedDomain` probe using the configured session and projection fields accessible to callers. The external harness imports `exchangeonline` and invokes this probe. Ordinary builds omit the bridge. Confirm both builds with `go build ./...` and `go test -tags=integration ./tests/integration/pilot -run "^$"`.

### Out of scope

Other accepted-domain parameter combinations and write operations belong to the batch 2 resource family. GEN-01 owns the public typed bindings.

### Notes for the implementer

Exchange.AdminAPI.Manage is the delegated Admin API permission. PowerShell module authorization and Exchange RBAC have independent roles in this comparison.

## Acceptance criteria

- [ ] The adapter follows the public URL, payload, headers and continuation contract and rejects a continuation outside the approved route before sending a bearer token.
- [ ] (After merge, maintainer) The two authorized reads produce identical domain/default pairs on the selected projection.

## Verification

1. Add and run `go test ./exchangeonline/internal/protocol/adminapi -run '^TestAcceptedDomainContract$' -count=1 -v`. Assert method, path, anchor, payload and page aggregation against a two-page HTTP fixture. Table-test omitted Identity and ResultSize, explicit Identity, finite ResultSize and Unlimited. For an untrusted host, a same-host different tenant and a same-host different endpoint on page two, assert zero continuation requests and a typed error.
2. Run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveAcceptedDomain$' -count=1 -v` with the documented public API auth config and a pinned delegated PowerShell reference session. Fail on missing inputs, no domains, or differing pairs. Run both clients with no optional fields, Identity set to a known accepted domain, ResultSize 1, and ResultSize Unlimited, using the same selector on the pinned Get-AcceptedDomain reference. Require exact domain/default match for the identity and unlimited/unfiltered cases. For the capped case require one valid pair from the full reference set, preserving order only if the reference establishes it. Record each verified parameter subset separately. Record unsupported tenant/rollout as pending. Supply a fresh private reference result bound to the same run, tenant, principal and command, compare locally and publish only counts and match outcome.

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

Only the parameter projection proven against the documented endpoint can be advertised as part of the pilot. Source: INDEX, protocol pilots.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **protocol**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The INDEX pilot gate requires the evidence specified above. Suggested implementer is a Go SDK engineer with Exchange protocol and tenant lab experience.

Suggested PR title `feat(adminapi): read accepted domains`.

## Architecture decision alignment

INDEX records the agreed architecture. Only the parameter projection proven against the documented endpoint can be advertised as part of the pilot. Source: INDEX, protocol pilots.
