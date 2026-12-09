<!-- weave-backlog:exchangeonline:v1:EPIC-CORE -->
Backlog ID `EPIC-CORE` · Product baseline INDEX · Base `main@20b384ca8678fee58c21e4146036cb1df002a6d2`

## Outcome

Resource packages and callers share an isolated Exchange client, a typed service registry and a configurable authenticated Resty executor. The target begins with a repository template and no Go module.

## Agreed behavior

Local constructors bind identity and environment, validate options and compose a registry. Adapters select the audience, trusted origin, paging behavior and replay policy for each operation. The credential provider acquires a token only when the executor sends a request. [Teams SDK constructor](https://github.com/deploymenttheory/go-sdk-msteams/blob/c99e7bda092b3239be09f1c0c32af573ad7e3c49/msteams/client.go)

## Implementation tickets

- [ ] CORE-01 — SDK client, P0. Construct isolated clients and typed registry.
- [ ] CORE-02 — SDK transport, P0. Send authenticated requests through Resty.

## Epic acceptance

- [ ] The SDK maintainer reviews a constructor-to-executor test with two distinct identity bindings sharing a borrowed transport. For each, issue an authorized fixture request. The server and provider observe precisely its bound audience and identity. Closing one client allows the second to complete its request.
- [ ] Inspect the race-test results and credential-redaction assertions. A failed continuation returns completed rows and a terminal error. A cancelled wait and a terminal client close neither replay a mutation nor close a caller-owned transport.

## Planning

Milestone **Native Exchange pilot**. Priority **P0**. The typed registry and transport contracts enable auth and route work to proceed independently. CORE-02 owns the constructor-to-executor integration test and records its result for the maintainer’s epic signoff.

## Architecture decision alignment

INDEX selects typed per-client services, explicit options, a native Go runtime and Resty v2 as the Exchange HTTP transport. No repository product ADR exists at the base revision.
