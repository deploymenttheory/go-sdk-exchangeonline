# Exchange Online PowerShell reference catalogue

The static catalogue records declarations shipped in the PowerShell Gallery archive pinned in [module.lock.json](module.lock.json). It is the starting point for comparing role-specific command metadata from connected Exchange Online sessions.

From the repository root, download the pinned archive into a temporary directory and verify the checked-in catalogue. Use Python 3.9 or newer.

```sh
exo_ref_dir="$(mktemp -d)"
EXO_NUPKG="$exo_ref_dir/ExchangeOnlineManagement.3.11.1.nupkg"
curl -fsSL https://www.powershellgallery.com/api/v2/package/ExchangeOnlineManagement/3.11.1 -o "$EXO_NUPKG"
python3 tools/reference/static.py --archive "$EXO_NUPKG" --check
python3 -m unittest discover -s tools/reference -p test_static.py
```

To regenerate `catalogue/static.json`, run the same extraction without `--check`. The script checks the SHA-256 before opening the archive. It parses the manifest, script declarations and help XML as data. Extraction works offline using a local copy of the archive.

The `commands` object uses the manifest spelling when an export and its help differ in case. Each entry keeps its manifest field, MAML syntax and parameter declarations, and Core and Desktop script evidence as separate sources. Script declarations include archive member paths and line numbers. A null dynamic availability or unnamed MAML parameter set indicates that the static declaration leaves that fact unresolved. The `help_status` field preserves exports whose help records are missing. Connected discovery must determine which commands and parameter sets each tenant and principal can use.
