<!-- weave-backlog:exchangeonline:v1:PILOT-02 -->
Backlog ID `PILOT-02` · Epic EPIC-PILOT · Product baseline INDEX

## Outcome

Read a mailbox through the Exchange module command route using Get-Mailbox -Identity. Supply the command-read adapter and the reusable authentication acceptance test.

## Implementation

**Needs the maintainer.** Before tenant comparison, provision a test mailbox, grant an identity Get-Mailbox access and supply a token accepted for the module-compatible route. Use an isolated, authorized Exchange session with the pinned module.

### Read first

Recheck the template and SDK layout at the start against the default branch. The [base tree](https://github.com/deploymenttheory/go-sdk-exchangeonline/tree/20b384ca8678fee58c21e4146036cb1df002a6d2) has Go lint configuration but no Go module or SDK. Paths and test names below are proposed. The AdminApiProvider assembly in [ExchangeOnlineManagement 3.11.1](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1) contains CmdletInfo and InvokeCommand contract hints. Compare the [Get-Mailbox parameter sets](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-mailbox?view=exchange-ps) with REF-02.

### Changes

1. Observe the authorized Get-Mailbox call in the pinned module. Record sanitized evidence for the actual service family, authority/audience, discovery or session establishment, request envelope, anchor, errors and response shape. Redact tokens, mailbox names, domains and GUIDs before storing fixtures. If the route cannot be verified, keep the ticket open with the specific failed step.
2. Add the internal command executor and Get-Mailbox identity binding in `exchangeonline/internal/protocol/command` using CORE-02. Use the dynamically imported command, preserve warnings and identify service errors even when the HTTP envelope succeeds. Decode ExchangeGuid, RecipientTypeDetails and the CustomAttribute15 projection needed by PILOT-04. Supply fixtures and a live comparison entry point.
3. Add TestLiveModuleMailbox under `tests/integration/pilot`. Read EXO_PILOT_MAILBOX from the local lab. Resolve a configured Go client using NewClientFromEnv by default. Use the CORE-01 helper `tests/integration/authprofiles.Client(os.Getenv("EXO_PILOT_AUTH_PROFILE"))`. An empty selector uses NewClientFromEnv. Unknown names fail before network I/O. AUTH-05 owns the external-token and renewable-provider profile builders. Document invoking the live comparison with a registered profile. Implement an oracle helper at `tests/integration/pilot/oracle-mailbox.ps1`. Run it in an already connected PowerShell process after the maintainer selects the matching lab profile. Verify ExchangeOnlineManagement 3.11.1, read the active Exchange connection, bind the reference to the run nonce, mailbox, cloud, home and target tenant, profile and actor, and call Get-Mailbox -Identity on EXO_PILOT_MAILBOX. Pass success fields or a classified RBAC denial through a private temporary result named by EXO_PILOT_ORACLE_FILE. Set EXO_PILOT_RUN_ID uniquely for each paired run. Reject stale, mismatched or missing metadata and ambiguous active sessions. Verify the selected mode against connection data where exposed and document the operator attestation required for opaque provider tokens. Keep raw identities in the private comparison only.
4. Add EXO_PILOT_EXPECT_DENIAL=true for a separately authorized negative lab run. Require successful token acquisition for the chosen credential and classified Exchange RBAC denial for both clients. Recognize the observed HTTP 403 and in-envelope permission error forms. Credential failure, network failure, missing oracle or generic HTTP/command errors fail this proof. Document safe setup, the validation fields and where each auth profile obtains a matching PowerShell session.

Bridge the live harness to the adapter in a dedicated `exchangeonline/pilot_command_2.go` file guarded by `//go:build integration`. In the client-owning package expose the integration-only `PilotModuleMailbox` probe using the configured session and projection fields accessible to callers. The external harness imports `exchangeonline` and invokes this probe. Ordinary builds omit the bridge. Confirm both builds with `go build ./...` and `go test -tags=integration ./tests/integration/pilot -run "^$"`.

### Out of scope

PILOT-03 owns optimized mailbox reads. AUTH tickets own credential-specific configuration examples and subsequent platform runs. GEN-01 owns the public method.

### Notes for the implementer

Treat an observed private route as versioned compatibility evidence. A similar named endpoint in Admin API v2.0 has different parameters and permission requirements.

## Acceptance criteria

- [ ] Ordinary and denied command responses decode correctly through the module route, including command errors inside successful HTTP responses.
- [ ] (After merge, maintainer) For the selected mailbox and identity, Go and PowerShell agree on ExchangeGuid and RecipientTypeDetails and on the observed CustomAttribute15 value or absence. The harness accepts a public client credential profile and distinguishes the expected Exchange RBAC denial from credential acquisition failures.

## Verification

1. Run `go test ./exchangeonline/internal/protocol/command -run '^TestGetMailboxContract$' -count=1 -v`. Assert the pinned fixture request and result, then inject HTTP 403 and an in-envelope terminating error and require distinct typed failures. Verify warnings survive a successful envelope. Add table cases for negative mode with valid RBAC denials (including HTTP 200) and require failure on no token, unrelated denial, network failure, stale nonce, wrong tenant, wrong principal/profile, or missing oracle file.
2. Run `go test -tags=integration ./tests/integration/pilot -run '^TestLiveModuleMailbox$' -count=1 -v` after running `& ./tests/integration/pilot/oracle-mailbox.ps1` in the matching live PowerShell session with the fresh run nonce and private file. Run once using the external-provider profile for success and once with a fresh denied-profile oracle and EXO_PILOT_EXPECT_DENIAL=true. Require evidence of token acquisition plus matching Exchange RBAC errors in the second run; reject missing, expired or invalid credentials. Reject missing configuration, missing reference or an empty result. Report only auth mode, host kind, cloud label, tenant context class, field match and pass/denial. A denied read does not satisfy a positive run.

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

Keep the module command path distinct from the optimized Get-EXOMailbox path. Source: INDEX, SDK architecture.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Component **protocol**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The INDEX pilot gate requires the evidence specified above. Suggested implementer is a Go SDK engineer with Exchange protocol and tenant lab experience.

Suggested PR title `feat(mailboxes): read mailbox details through the Exchange command route`.

## Architecture decision alignment

INDEX records the agreed architecture. Keep the module command path distinct from the optimized Get-EXOMailbox path. Source: INDEX, SDK architecture.
