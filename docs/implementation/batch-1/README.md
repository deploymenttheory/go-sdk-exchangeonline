# Exchange Online SDK · batch 1 publication preview

**Proposed for deploymenttheory/go-sdk-exchangeonline.** Create one baseline, five epics and sixteen implementation tickets. Each title below opens the exact Markdown body. [Research and plan](../exchange-online-sdk.md) · [Drafting brief](brief.md) · [Owner decisions and drafting rulings](decisions-01.md)

The inspected GitHub baseline is main@20b384ca8678fee58c21e4146036cb1df002a6d2. The repository had zero open or closed issues after filtering pull requests, zero milestones, eleven general-purpose labels and no native issue relationships. All issues, labels, milestones and relationships listed here are proposed additions. Existing labels remain available for ordinary project use. The namespace for stable identity markers is `exchangeonline`.

## Milestones

| Code | Milestone | Exit condition |
|---|---|---|
| R | Reference inventory | Reproduce the package inventory and reconcile connected delegated and application observations with documented candidates. |
| N | Native Exchange pilot | A public Go caller can run ordinary and optimized mailbox reads. The four protocol pilots have evidence, including read-back and restoration, and the generated SDK and examples pass verification. |
| A | Exchange authentication parity | Credential modes and cloud/tenant variants have implementation and authorization evidence on their applicable platforms. Unverified combinations stay open. |
| F | Exchange command and authentication parity | All subsequent resource-family tickets, command and parameter coverage, authentication parity and release drift checks are verified. Batch 2 will supply the named resource tickets. |

Milestones have no due dates. The native pilot needs the external-token provider, so AUTH-05 is scheduled in the pilot milestone. It contributes to the authentication epic’s later integrated acceptance.

## Issues and native relationships

| Exact title and body | Milestone | Labels | Native parent | Directly blocked by |
|---|---|---|---|---|
| [Exchange Online SDK: implementation backlog and product baseline](INDEX.md) | F | `type:backlog`, `priority:P0` | — | — |
| [\[Epic REF\] Exchange command inventory](EPIC-REF.md) | R | `type:epic`, `priority:P0`, `area:ref` | — | — |
| [\[REF-01\] Pin the PowerShell module and extract its static catalogue](REF-01.md) | R | `type:task`, `priority:P0`, `area:ref`, `component:reference` | EPIC-REF | — |
| [\[REF-02\] Reconcile connected commands and cloud applicability](REF-02.md) | R | `type:task`, `priority:P0`, `area:ref`, `component:reference` | EPIC-REF | REF-01 |
| [\[Epic CORE\] Configurable native client](EPIC-CORE.md) | N | `type:epic`, `priority:P0`, `area:core` | — | — |
| [\[CORE-01\] Construct isolated clients and a typed service registry](CORE-01.md) | N | `type:task`, `priority:P0`, `area:core`, `component:client` | EPIC-CORE | — |
| [\[CORE-02\] Send authenticated Exchange requests through Resty](CORE-02.md) | N | `type:task`, `priority:P0`, `area:core`, `component:client` | EPIC-CORE | CORE-01 |
| [\[Epic AUTH\] Exchange authentication](EPIC-AUTH.md) | A | `type:epic`, `priority:P1`, `area:auth` | — | PILOT-02 |
| [\[AUTH-01\] Acquire delegated browser, device and password credentials](AUTH-01.md) | A | `type:task`, `priority:P1`, `area:auth`, `component:authentication` | EPIC-AUTH | CORE-01 |
| [\[AUTH-02\] Sign in through Windows Web Account Manager](AUTH-02.md) | A | `type:task`, `priority:P1`, `area:auth`, `component:authentication` | EPIC-AUTH | AUTH-01 |
| [\[AUTH-03\] Authenticate with application certificates and Windows thumbprints](AUTH-03.md) | A | `type:task`, `priority:P1`, `area:auth`, `component:authentication` | EPIC-AUTH | CORE-01 |
| [\[AUTH-04\] Authenticate with Azure managed identities](AUTH-04.md) | A | `type:task`, `priority:P1`, `area:auth`, `component:authentication` | EPIC-AUTH | CORE-01 |
| [\[AUTH-05\] Bind external tokens and renewable providers](AUTH-05.md) | N | `type:task`, `priority:P0`, `area:auth`, `component:authentication` | EPIC-AUTH | CORE-01 |
| [\[AUTH-06\] Resolve Exchange cloud and delegated customer contexts](AUTH-06.md) | A | `type:task`, `priority:P1`, `area:auth`, `component:authentication` | EPIC-AUTH | CORE-01 |
| [\[Epic PILOT\] Exchange protocol verification](EPIC-PILOT.md) | N | `type:epic`, `priority:P0`, `area:pilot` | — | — |
| [\[PILOT-01\] Read accepted domains through the public Admin API](PILOT-01.md) | N | `type:task`, `priority:P0`, `area:pilot`, `component:protocol` | EPIC-PILOT | REF-02, CORE-02, AUTH-05 |
| [\[PILOT-02\] Read mailboxes through the module command route](PILOT-02.md) | N | `type:task`, `priority:P0`, `area:pilot`, `component:protocol` | EPIC-PILOT | REF-02, CORE-02, AUTH-05 |
| [\[PILOT-03\] Read mailboxes through the optimized EXO route](PILOT-03.md) | N | `type:task`, `priority:P0`, `area:pilot`, `component:protocol` | EPIC-PILOT | REF-02, CORE-02, AUTH-05 |
| [\[PILOT-04\] Update and restore a disposable mailbox](PILOT-04.md) | N | `type:task`, `priority:P0`, `area:pilot`, `component:protocol` | EPIC-PILOT | PILOT-02 |
| [\[Epic GEN\] Generated services and release evidence](EPIC-GEN.md) | N | `type:epic`, `priority:P0`, `area:gen` | — | — |
| [\[GEN-01\] Generate typed services, registry entries and an examples index](GEN-01.md) | N | `type:task`, `priority:P0`, `area:gen`, `component:generation` | EPIC-GEN | PILOT-01, PILOT-03, PILOT-04 |
| [\[GEN-02\] Verify the pilot release, catalogue drift and batch 2 handoff](GEN-02.md) | N | `type:task`, `priority:P0`, `area:gen`, `component:verification` | EPIC-GEN | GEN-01 |

**Ready implementation work:** REF-01 and CORE-01. EPIC-AUTH depends on the PILOT-02 live command harness for integrated signoff. Epic membership is a separate relationship. A live proof recorded after merge keeps the corresponding evidence item open until the maintainer records the result.

## Proposed labels

| Label | Color | Description |
|---|---|---|
| `type:backlog` | `#5319e7` | Product baseline and coverage index |
| `type:epic` | `#8250df` | Integrated capability and its child issues |
| `type:task` | `#c5def5` | Bounded implementation or verification outcome |
| `priority:P0` | `#b60205` | Foundation, integrity or delivery gate |
| `priority:P1` | `#d93f0b` | Required release capability |
| `area:ref` | `#1d76db` | Exchange command inventory |
| `area:core` | `#1d76db` | Configurable native client |
| `area:auth` | `#1d76db` | Exchange authentication |
| `area:pilot` | `#1d76db` | Exchange protocol verification |
| `area:gen` | `#1d76db` | Generated services and release evidence |
| `component:reference` | `#0e8a16` | Package and catalogue evidence |
| `component:client` | `#0e8a16` | Client lifecycle and shared HTTP transport |
| `component:authentication` | `#0e8a16` | Credential providers and context binding |
| `component:protocol` | `#0e8a16` | Exchange route adapters and differential tests |
| `component:generation` | `#0e8a16` | Typed Go generation and examples |
| `component:verification` | `#0e8a16` | Release and coverage verification |

The target has no example implementation issue or epic. The closest project examples are the Teams SDK’s [authentication and service acceptance ticket](https://github.com/deploymenttheory/go-sdk-msteams/issues/298) and [policy epic](https://github.com/deploymenttheory/go-sdk-msteams/issues/17). Their type, priority, area and component label dimensions are carried forward here.

## Publication and verification

Publication uses the exact bodies linked above. Substitute issue links for local body links and stable-ID references, retaining all identity markers, command names and literal test data. Create the native parent and blocker relationships in the table, then read back each body, label set, milestone, parent and blocker set. Resolve any existing matching marker before creating an issue. Batch 2 requires its own catalogue-derived preview and approval.

### Review record · 8 December 2026

Independent reviewers read INDEX, the five epics and all sixteen task bodies. Re-review confirmed the corrections to catalogue staging and alias retention, token isolation, broker and certificate prerequisites, HTTP replay, oracle setup, build-tagged integration access, interrupted write recovery and generation coverage. These are reviews of proposed work.

A read-only check against the 30 tracked files at the base revision confirmed the new packages, capture scripts and named tests are absent. The 39 numbered verification items correspond to 39 acceptance criteria across the sixteen tasks. The dependency graph is acyclic, all referenced stable IDs resolve, and each task has exactly one parent. The two source inputs checked locally were the Gallery archive and Microsoft Learn command index. SDK behavior, platform authentication and tenant execution require the implementation and environments described in the tickets.
