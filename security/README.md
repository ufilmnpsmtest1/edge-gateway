# Security

This folder holds the security records Product Security Manager (PSM) keeps for this repository.

- `security/threat-models/`: the threat models engineering keeps, in any tool's format, and beside each the approval record PSM writes when a version is approved (`{name}.psm.json`: the version, its status, who approved it and when, and the SHA-256 of the model file).
- `security/releases/{version}/release.psm.json`: the record of a release, written by PSM when a release is recorded.

PSM writes here only by pull request, never to the default branch directly, and never outside this folder. Change the threat models as you would any file; PSM reads what is merged.
