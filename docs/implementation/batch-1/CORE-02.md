<!-- weave-backlog:exchangeonline:v1:CORE-02 -->
Backlog ID `CORE-02` · Epic EPIC-CORE · Product baseline INDEX

## Outcome

Send cancellable authenticated Exchange requests through a client-owned Resty v2 transport. Supply the common executor to resource adapters and keep route choices in operation descriptors.

## Implementation

**Needs the maintainer.** None.

### Read first

Recheck the named sources against the current default branch before editing. The base is `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Report any material change on this issue. Read CORE-01 for the auth provider, binding, lifecycle and registry. The [Teams dependency list](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/go.mod) pins Resty v2. The [public Exchange API](https://learn.microsoft.com/en-us/exchange/reference/admin-api-get-started) illustrates paging and mailbox routing.

### Changes

1. Build the shared executor in `exchangeonline/client` using Resty v2. Accept a validated descriptor carrying trusted endpoint/profile, audience, method, applicable mailbox hint and replay policy. Obtain tokens from the session provider under the supplied context. Accept an injected http.Client, timeout, proxy, TLS, retry budget, concurrency limit, logger and tracer through client options. Preserve ownership and expose only credential-free diagnostics.
2. Expose page iteration to adapters. Validate absolute continuation targets and redirects against the operation’s trusted endpoint before attaching credentials, propagate cancellation while waiting for a slot, and surface partial pages plus the terminal error. Preserve service status, retry guidance, correlation identifier, warnings and typed errors. Honor Retry-After inside a bounded budget. For mutations, disable automatic redirect-following even on the same origin. Require an explicit replay-safe policy for retries, including read operations carried over POST.
3. Build httptest endpoints, a recording provider, a retry clock seam and log/trace capture. Exercise authorized success, an expired or rejected provider, paging, untrusted redirect, 403, 429, ambiguous mutation failure and concurrent cancellation. Set up a client through the public constructor with an injected HTTP client to prove option wiring. Add a two-client constructor-to-executor test with separate providers and bindings sharing one borrowed transport. Close one client, exercise each session and assert the remaining client can complete its own bound request.

### Out of scope

Concrete route paths, parameter encoding and observed service behavior belong to EPIC-PILOT. Credential refresh implementations and environment catalogues belong to EPIC-AUTH.

### Notes for the implementer

Both a read and a write can use POST. A transport timeout or 503 does not establish whether a mutation took effect.

## Acceptance criteria

- [ ] A configured client sends the expected audience and routing hint to the trusted host, returns typed denied/provider errors, and keeps credentials out of logs and traces.
- [ ] Continuation pages retain completed results on failure. A foreign continuation or redirect cannot receive a bearer token.
- [ ] A replay-safe 429 honors retry guidance and succeeds within budget. An ambiguous write runs once, and waiting for a concurrency slot respects cancellation.

- [ ] A shared caller transport supports two independent public clients through one client’s close.

## Verification

Add these proof entry points as part of this ticket. Attach their results to the PR, with the named live proof attached to the issue when applicable.

1. Run `go test ./exchangeonline/... -run TestBoundRestyRequest`. Assert token request fields, trusted-server headers, injected client and proxy/timeout/TLS settings, a provider failure with zero HTTP calls, a 403 error with correlation ID and zero seeded secrets in captured diagnostics.
2. Run `go test ./exchangeonline/... -run TestContinuationTrust`. Use trusted and foreign httptest servers. Return one successful page before an error. Assert returned rows plus error, and zero authenticated requests to the foreign server for both next-link and redirect cases.
3. Run `go test -race ./exchangeonline/... -run TestReplayAndCancellation`. Advance the fixture clock over Retry-After and assert two safe-read attempts, one ambiguous-write attempt, exactly one send when a same-origin 307 or 308 points a mutation at a second handler, and a context error for a cancelled waiter at concurrency one.

4. Run `go test -race ./exchangeonline/... -run TestBoundClientsShareTransport`. Assert successful requests under each binding before close and only the still-open binding afterward. Record the correlated sanitized server/provider calls.

## Dependencies

Direct blocker **CORE-01** supplies the session, borrowed HTTP option extension point and token provider contract used to construct the executor.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Every Exchange transport adapter uses Resty through the shared client. Limit credentials and automatic replay to the declared operation contract.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Scope owner **SDK engineer**. The INDEX decision on Teams-style client construction and transport assigns this contract to CORE-02 at `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Suggested PR title `feat(transport): execute bound Exchange requests with Resty`.

## Architecture decision alignment

Every Exchange transport adapter uses Resty through the shared client. Limit credentials and automatic replay to the declared operation contract. The agreed product baseline INDEX records this decision. The base tree contains no product ADR.
