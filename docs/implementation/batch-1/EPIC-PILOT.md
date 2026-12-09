<!-- weave-backlog:exchangeonline:v1:EPIC-PILOT -->
Backlog ID `EPIC-PILOT` · Product baseline INDEX

## Outcome

Establish which native Exchange routes and credential contexts deliver the four pilot operations. Provide versioned evidence that generated services can consume.

## Agreed behavior

Use a configured Resty transport, an explicit token audience for each route and PowerShell 3.11.1 module behavior as the oracle. Run both clients against the same authorized organization and object. Record differences at parameter and output-property granularity. All adapters live behind the native client boundary.

## Implementation tickets

- [ ] PILOT-01 — protocol, P0. Get-AcceptedDomain using the public Admin API.
- [ ] PILOT-02 — protocol, P0. Get-Mailbox via the connected command route and a reusable live authentication proof.
- [ ] PILOT-03 — protocol, P0. Get-EXOMailbox with minimum and explicit projections.
- [ ] PILOT-04 — protocol, P0. Set-Mailbox and recovery for the designated test mailbox.

## Epic acceptance

- [ ] The maintainer checks a single comparison bundle against the four catalogue rows. Each row identifies the pinned module version, sanitized fixture, credential context, route, approved parameters and native-versus-PowerShell field comparison. Both mailbox reads resolve the same fixture identity and retain their distinct property contracts.
- [ ] The maintainer verifies the write marker appeared and the original attribute state was restored, and confirms the transport tests cover denied authorization, malformed service errors and ambiguous writes. Missing live evidence keeps the corresponding pilot claim pending.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The target template has no route implementation. INDEX defines these four pilots as the implementation evidence for the first generated services.

## Architecture decision alignment

INDEX adopts independent public API, module command and optimized adapters. The [Admin API overview](https://learn.microsoft.com/en-us/exchange/reference/admin-api-overview) bounds the first adapter. The [packaged module](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1) supplies the compatibility reference for the others.
