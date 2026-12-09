<!-- weave-backlog:exchangeonline:v1:EPIC-GEN -->
Backlog ID `EPIC-GEN` · Product baseline INDEX

## Outcome

Make typed, example-backed services available through one Exchange registry, prove the pilot release and hand the reconciled command catalogue to the second backlog batch.

## Agreed behavior

Use reproducible generation from reviewed mappings plus handwritten adapters. Every public command and parameter subset links to an example, route and evidence. The checked-in catalogue also represents missing operations and constraints.

## Implementation tickets

- [ ] GEN-01 — generation, P0. Emit and exercise committed bindings, registry entries and public examples.
- [ ] GEN-02 — verification, P0. Verify public callers, detect catalogue drift and allocate the remaining named work.

## Epic acceptance

- [ ] From a clean implementation checkout, a release reviewer regenerates with go generate ./..., observes no diff, runs the public examples, and traces each pilot operation from its index entry to the generated method, adapter and proof.
- [ ] The maintainer compares the public Go mailbox-read results with the module and reviews the restored-write and accepted-domain records. A change or an unassigned parameter in a candidate catalogue is visible in the batch 2 report. Full parity can be claimed only when each remaining row and applicable authentication mode has qualifying evidence.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. Base revision `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. The base project has no generator. INDEX makes the public native mailbox reads the first usable milestone.

## Architecture decision alignment

INDEX follows the [Teams SDK registry](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/teams_admin_api/services.go). GEN-01 builds the Go-facing API and GEN-02 verifies it against the PowerShell baseline.
