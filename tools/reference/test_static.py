import hashlib
import tempfile
import unittest
import zipfile
from pathlib import Path

from static import HELP, MANIFEST, SCRIPTS, inspect_archive, run


class StaticCatalogueTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.archive = Path(directory.name) / "reference.nupkg"
        self.output = Path(directory.name) / "static.json"
        with zipfile.ZipFile(self.archive, "w") as bundle:
            bundle.writestr(MANIFEST, """@{
RootModule = if ($PSEdition -eq 'Core') { 'core.psm1' } else { 'desktop.psm1' }
FunctionsToExport = @('Connect-Sample')
CmdletsToExport = @('Get-Sample', 'Get-Undocumented')
}""".encode("utf-16"))
            for edition, member in SCRIPTS.items():
                extra = "" if edition == "Desktop" else """
    DynamicParam
    {
        $device = New-Object System.Management.Automation.RuntimeDefinedParameter('Device', [switch], $attributes)
        $another = New-Object System.Management.Automation.RuntimeDefinedParameter($name, $type, $attributes)
    }
"""
                bundle.writestr(member, """function Connect-Sample
{
    param(
        [string[]] $CommandName = @("*")
    )
""" + extra + "    process { throw 'Only parse this script' }\n}\n")
            bundle.writestr(HELP[0], """
<helpItems xmlns:c="urn:test:command" xmlns:m="urn:test:maml">
  <c:command>
    <c:details><m:name>get-Sample</m:name></c:details>
    <c:syntax><c:syntaxItem>
      <c:parameter required="true" position="named">
        <m:name>Identity</m:name>
        <c:parameterValue>String</c:parameterValue>
      </c:parameter>
    </c:syntaxItem></c:syntax>
  </c:command>
</helpItems>""")
            for member in HELP[1:]:
                bundle.writestr(member, "<helpItems/>")
        self.lock = {"sha256": hashlib.sha256(self.archive.read_bytes()).hexdigest()}

    def test_tampered_archive_preserves_output(self):
        original = b"last good catalogue\n"
        self.output.write_bytes(original)
        with self.archive.open("ab") as archive:
            archive.write(b"tampered")
        with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
            run(self.archive, self.output, self.lock)
        self.assertEqual(self.output.read_bytes(), original)

    def test_export_without_help(self):
        commands = inspect_archive(self.archive, self.lock)["commands"]
        missing = commands["Get-Undocumented"]
        self.assertEqual(missing["manifest"]["member"], MANIFEST)
        self.assertEqual(missing["help_status"], "missing")
        self.assertEqual(missing["help"], [])
        documented = commands["Get-Sample"]
        self.assertEqual(documented["help_status"], "documented")
        syntax = documented["help"][0]["syntax"][0]
        self.assertIsNone(syntax["parameter_set_name"])
        self.assertEqual(syntax["parameters"], [
            {"name": "Identity", "type": "String", "required": "true", "position": "named"}
        ])

    def test_keeps_edition_declarations_and_unknown_dynamic_metadata(self):
        scripts = inspect_archive(self.archive, self.lock)["commands"]["Connect-Sample"]["scripts"]
        self.assertEqual(scripts["Desktop"]["dynamic_parameters"], [])
        self.assertEqual(scripts["Core"]["parameters"], [{"name": "CommandName", "type": "string[]", "line": 4}])
        known, unresolved = scripts["Core"]["dynamic_parameters"]
        self.assertEqual((known["name"], known["type"]), ("Device", "switch"))
        self.assertIsNone(known["availability"])
        self.assertIsNone(unresolved["name"])
        self.assertIsNone(unresolved["type"])


if __name__ == "__main__":
    unittest.main()
