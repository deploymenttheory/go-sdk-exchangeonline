<!-- weave-backlog:exchangeonline:v1:REF-01 -->
Backlog ID `REF-01` · Epic EPIC-REF · Product baseline INDEX

## Outcome

Produce a reproducible, offline-readable inventory of the declarations shipped in ExchangeOnlineManagement 3.11.1. This is input to connected discovery.

## Implementation

**Needs the maintainer.** None.

### Read first

Recheck the named sources against the current default branch before editing. The base is `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Report any material change on this issue. The root README describes a template and the base tree has no reference catalogue. The [pinned package](https://www.powershellgallery.com/packages/ExchangeOnlineManagement/3.11.1) supplies a manifest, two connection scripts and compiled-module help XML.

### Changes

1. Create `catalogue/module.lock.json` with package name, GA version, exact Gallery download URI and SHA-256 `0b412656b758d8ea57978af3ea6cd28db8443318c86cf52375545d4341e97591`. Add a documented fetch step and keep the downloaded binary outside version control.
2. Create `tools/reference/static.py` using Python standard library and a locally supplied archive. Verify its digest before parsing. Extract the two explicit export arrays as data without importing the module. Read all three packaged help XML files for parameter and syntax evidence and record edition-specific connection script and dynamic-parameter declarations with source-member references. Preserve ambiguous and undocumented declarations as unknown.
3. Write deterministic `catalogue/static.json` keyed by command and source kind, retaining the manifest, help and edition as separate evidence. Add unit fixtures for a modified archive and a declaration missing help. Add a check mode that compares the pinned archive extraction to the committed catalogue.

### Out of scope

Connected command scope and roles belong to REF-02. Future package drift belongs to GEN-02.

### Notes for the implementer

The manifest selects an edition at runtime. Parsing the whole manifest as a literal PowerShell data file can fail on its conditional root module.

## Acceptance criteria

- [ ] The pinned archive yields four explicit functions and 33 explicit compiled cmdlets with traceable sources. Both edition scripts and all three help files are represented.
- [ ] A modified package fails digest validation without replacing the last good catalogue. Missing help preserves the export.
- [ ] A repeat extraction matches the committed catalogue byte for byte.

## Verification

Add these proof entry points as part of this ticket. Attach their results to the PR, with the named live proof attached to the issue when applicable.

1. Run the proposed `python3 tools/reference/static.py --archive "$EXO_NUPKG" --check` on the downloaded pin. Make check mode assert both manifest counts, both edition names and all three help members and preservation of Connect-DefenderForOffice365 and Get-VivaFeatureCategory with missing-help status, and exit zero only on a complete match.
2. Run `python3 -m unittest discover -s tools/reference -p test_static.py`. Include cases named `test_tampered_archive_preserves_output` and `test_export_without_help`. Assert the original output bytes survive the failure and the second fixture retains its command.
3. Run `python3 tools/reference/static.py --archive "$EXO_NUPKG" --output catalogue/static.json` twice, then `git diff --exit-code HEAD -- catalogue/static.json` against the candidate commit. Expect identical bytes.

## Dependencies

None. Ready to start.

## Applicable product rules

Shared rules, revision 1, from INDEX

1. Implement the Exchange connection surface in native Go. Use the pinned PowerShell module as the behavior oracle. Source: INDEX, product baseline.
2. Give every claimed behavior a named proof against the implementation. Preserve failures and record unavailable environments as pending. Source: INDEX, delivery gates.
3. The maintainer supplies tenant roles, eligible hosts and permission for live writes. Keep credentials and tenant identifiers out of evidence. Source: INDEX, maintainer steps.
4. For Go changes run the planned go test ./... suite and repository Go lint workflow. Resolve discrepancies against the pinned reference and record unresolved decisions on the issue. Source: INDEX and .github/workflows/go-lint.yml.

Keep static exports separate from tenant-observed commands and from documented candidates.

## Planning

Milestone **Reference inventory**. Priority **P0**. Scope owner **Reference engineer**. The INDEX decision on catalogue evidence assigns this contract to REF-01 at `main@20b384ca8678fee58c21e4146036cb1df002a6d2`. Suggested PR title `build(reference): pin Exchange module and extract static declarations`.

## Architecture decision alignment

Keep static exports separate from tenant-observed commands and from documented candidates. The agreed product baseline INDEX records this decision. The base tree contains no product ADR.
