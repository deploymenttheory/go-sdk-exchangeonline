"""Extract declarations from the pinned Exchange Online PowerShell archive."""

import argparse
import hashlib
import io
import json
import re
import sys
import tempfile
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path

CATALOGUE = Path(__file__).resolve().parents[2] / "catalogue"
MANIFEST = "ExchangeOnlineManagement.psd1"
EXPORTS = {"FunctionsToExport": "function", "CmdletsToExport": "cmdlet"}
SCRIPTS = {
    "Core": "netCore/ExchangeOnlineManagement.psm1",
    "Desktop": "netFramework/ExchangeOnlineManagement.psm1",
}
HELP = (
    "en-US/ExchangeOnlineManagement-help.xml",
    "en-US/Microsoft.Exchange.Management.ExoPowershellGalleryModule.dll-Help.xml",
    "en-US/Microsoft.Exchange.Management.RestApiClient.dll-Help.xml",
)

FUNCTION = re.compile(r"^function\s+([\w-]+)[ \t]*$", re.IGNORECASE | re.MULTILINE)
PARAM_BLOCK = re.compile(r"^    param\(\s*\n(.*?)^    \)", re.IGNORECASE | re.MULTILINE | re.DOTALL)
SCRIPT_TYPE = r"[\w.]+(?:\[\])?"
TYPED_PARAMETER = re.compile(rf"^\s*\[({SCRIPT_TYPE})\]\s+\$(\w+)\b", re.MULTILINE)
DYNAMIC_PARAMETER = re.compile(
    rf"RuntimeDefinedParameter\s*\(\s*'([\w-]+)'\s*,\s*\[({SCRIPT_TYPE})\]",
    re.IGNORECASE,
)


def script_text(data):
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        return data.decode("utf-16")
    return data.decode("utf-8-sig")


def manifest_exports(text):
    """Parse only literal export arrays from the manifest."""
    commands = {}
    for key, kind in EXPORTS.items():
        match = re.search(rf"^[ \t]*{key}\s*=\s*@\(([^)]*)\)", text, re.MULTILINE)
        if not match:
            raise ValueError(f"missing literal {key} array in {MANIFEST}")
        for literal in match[1].split(","):
            name = re.fullmatch(r"\s*'([\w]+-[\w]+)'\s*", literal)
            if not name:
                raise ValueError(f"unsupported value in {MANIFEST} {key}")
            if name[1].casefold() in commands:
                raise ValueError(f"duplicate manifest export {name[1]}")
            commands[name[1].casefold()] = {
                "name": name[1],
                "manifest": {"member": MANIFEST, "field": key, "kind": kind},
                "help": [],
                "scripts": {},
            }
    return commands


def help_parameter(node):
    name = node.findtext("{*}name")
    if not name:
        raise ValueError("unnamed MAML parameter")
    parameter = {"name": name}
    for field in ("required", "position", "pipelineInput", "aliases", "globbing", "variableLength"):
        if field in node.attrib:
            parameter[field] = node.attrib[field]
    typename = node.findtext("{*}type/{*}name") or node.findtext("{*}parameterValue")
    if typename:
        parameter["type"] = typename
    return parameter


def add_help(commands, member, data):
    root = ET.fromstring(data)
    for node in root.findall("{*}command"):
        name = node.findtext("{*}details/{*}name")
        if not name:
            raise ValueError(f"unnamed help entry in {member}")
        entry = commands.setdefault(
            name.casefold(), {"name": name, "manifest": None, "help": [], "scripts": {}}
        )
        entry["help"].append({
            "member": member,
            "parameters": [
                help_parameter(p) for p in node.findall("{*}parameters/{*}parameter")
            ],
            "syntax": [
                {
                    "parameter_set_name": item.get("parameterSetName"),
                    "parameters": [help_parameter(p) for p in item.findall("{*}parameter")],
                }
                for item in node.findall("{*}syntax/{*}syntaxItem")
            ],
        })


def add_script(commands, edition, member, text):
    """Record source declarations without evaluating PowerShell conditions."""
    text = text.replace("\r\n", "\n")
    matches = list(FUNCTION.finditer(text))
    for i, match in enumerate(matches):
        entry = commands.get(match[1].casefold())
        if entry is None or entry["manifest"]["kind"] != "function":
            continue
        stop = matches[i + 1].start() if i + 1 < len(matches) else len(text)
        function = text[match.end():stop]
        parameter_block = PARAM_BLOCK.search(function)
        if not parameter_block:
            raise ValueError(f"missing param declaration for {match[1]} in {member}")
        declaration = {
            "member": member,
            "line": text.count("\n", 0, match.start()) + 1,
            "parameters": [
                {
                    "name": p[2], "type": p[1],
                    "line": text.count("\n", 0, match.end() + parameter_block.start(1) + p.start(1)) + 1,
                }
                for p in TYPED_PARAMETER.finditer(parameter_block[1])
            ],
            "dynamic_parameters": [],
        }
        for dynamic in re.finditer(r"^.*\bRuntimeDefinedParameter\s*\(.*$", function, re.MULTILINE):
            if dynamic[0].lstrip().startswith("#"):
                continue
            parsed = DYNAMIC_PARAMETER.search(dynamic[0])
            declaration["dynamic_parameters"].append({
                "name": parsed[1] if parsed else None,
                "type": parsed[2] if parsed else None,
                "line": text.count("\n", 0, match.end() + dynamic.start()) + 1,
                "availability": None,
            })
        entry["scripts"][edition] = declaration


def inspect_archive(archive, lock):
    """Check the hash of the exact bytes passed to the archive parser."""
    data = archive.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != lock["sha256"]:
        raise ValueError(f"SHA-256 mismatch for {archive}: expected {lock['sha256']}, got {digest}")
    with zipfile.ZipFile(io.BytesIO(data)) as bundle:
        commands = manifest_exports(script_text(bundle.read(MANIFEST)))
        for edition, member in SCRIPTS.items():
            add_script(commands, edition, member, script_text(bundle.read(member)))
        for member in HELP:
            add_help(commands, member, bundle.read(member))
    for command in commands.values():
        command["help_status"] = "documented" if command["help"] else "missing"
    return {
        "schema_version": 1,
        "module": lock,
        "sources": {"manifest": MANIFEST, "help": list(HELP), "scripts": SCRIPTS},
        "commands": {c["name"]: c for c in commands.values()},
    }


def validate_reference(catalogue):
    by_kind = {"function": [], "cmdlet": []}
    for entry in catalogue["commands"].values():
        if entry["manifest"]:
            by_kind[entry["manifest"]["kind"]].append(entry)
    if tuple(map(len, by_kind.values())) != (4, 33):
        raise ValueError("expected four function and 33 cmdlet exports in the pinned package")
    if any(set(entry["scripts"]) != set(SCRIPTS) for entry in by_kind["function"]):
        raise ValueError("expected every exported function in both edition scripts")
    members = {h["member"] for entry in catalogue["commands"].values() for h in entry["help"]}
    if members != set(HELP):
        raise ValueError("expected command evidence from all three help members")
    missing_help = {
        entry["name"]
        for entries in by_kind.values() for entry in entries
        if entry["help_status"] == "missing"
    }
    if missing_help != {"Connect-DefenderForOffice365", "Get-VivaFeatureCategory"}:
        raise ValueError("unexpected missing-help exports in the pinned package")


def write_catalogue(output, content):
    with tempfile.NamedTemporaryFile(dir=output.parent, delete=False) as temp:
        temporary = Path(temp.name)
        try:
            temp.write(content)
            temp.close()
            temporary.replace(output)
        finally:
            temporary.unlink(missing_ok=True)


def run(archive, output, lock, check=False):
    catalogue = inspect_archive(archive, lock)
    validate_reference(catalogue)
    content = (json.dumps(catalogue, sort_keys=True, indent=2) + "\n").encode()
    if check:
        if output.read_bytes() != content:
            raise ValueError(f"{output} differs from the pinned archive extraction")
    else:
        write_catalogue(output, content)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", required=True, type=Path, help="Local pinned .nupkg file")
    parser.add_argument("--output", type=Path, default=CATALOGUE / "static.json")
    parser.add_argument("--check", action="store_true", help="Compare with the existing output")
    args = parser.parse_args()
    try:
        lock = json.loads((CATALOGUE / "module.lock.json").read_text(encoding="utf-8"))
        run(args.archive, args.output, lock, check=args.check)
    except (OSError, ValueError, KeyError, zipfile.BadZipFile, ET.ParseError) as error:
        print(error, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
