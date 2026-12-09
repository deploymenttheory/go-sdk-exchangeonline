# Batch 1 drafting brief

Target deploymenttheory/go-sdk-exchangeonline at main@20b384ca8678fee58c21e4146036cb1df002a6d2. Initial planning revision 44325ef differs only in a lint action pin. Namespace exchangeonline. No existing product ADR or backlog. The module reference is ExchangeOnlineManagement 3.11.1. Use one Markdown file per issue named for its stable ID. All proposed paths in issue bodies refer to the target. Source links may refer to Microsoft and the pinned Teams SDK.

| Epic | Stable IDs and titles |
|---|---|
| EPIC-REF · Exchange command inventory | REF-01 Pin module and extract static catalogue. REF-02 Reconcile connected commands and cloud applicability. |
| EPIC-CORE · Configurable native client | CORE-01 Construct isolated clients and typed registry. CORE-02 Send authenticated requests through Resty. |
| EPIC-AUTH · Exchange authentication | AUTH-01 Acquire delegated browser, device and password credentials. AUTH-02 Sign in through Windows WAM. AUTH-03 Authenticate with application certificates and Windows thumbprints. AUTH-04 Authenticate with Azure managed identities. AUTH-05 Bind external tokens and renewable providers. AUTH-06 Resolve Exchange cloud and delegated customer contexts. |
| EPIC-PILOT · Exchange protocol verification | PILOT-01 Read accepted domains via the public API. PILOT-02 Read mailboxes through the module command route. PILOT-03 Read mailboxes through the optimized EXO route. PILOT-04 Update and restore a disposable mailbox. |
| EPIC-GEN · Generated services and release evidence | GEN-01 Generate typed services, registry entries and examples index. GEN-02 Verify pilot release, catalogue drift and batch 2 handoff. |

Render issue bodies with the eight headings from plan-to-github-issues and marker exchangeonline:v1. Each task includes tailored changes, owner-only requirements, test entry point and expected result, true blockers, baseline and epic references. PR titles use conventional commits. The publication preview assigns labels and milestone to every issue. One index at INDEX. Draft leads return blocker lists and evidence concerns. Independent reviewers receive rendered tickets only.

## Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.
