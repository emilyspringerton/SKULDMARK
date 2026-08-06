## 2026-08-06

- Added GitHub Actions CI (go vet + go test). Not yet triggerable -- no GitHub remote exists for this repo yet (same gap GOLDENBAND had at its own S144-01).
- Initial version. SKULDMARK-25: a 25-character instrument identifier
  (`EIN` + 4-char MIC + 10-char padded symbol + 7-digit CIK + 1 checksum
  char), `Encode`/`Decode`/`Validate`, full test coverage including
  checksum-corruption detection. Public domain (Unlicense). Standalone
  module, no dependency on any other repo in the monorepo.
