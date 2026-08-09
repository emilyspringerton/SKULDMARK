## 2026-08-09

- fix(format): v1 layout — swap SYMBOL/CIK field widths (SYMBOL 10->7, CIK 7->10). Founder: ticker padding was way more than needed while CIK didn't cover the SEC's own real 10-digit max. Fixed before any real identifier was ever issued under the v0 layout — a correction, not a migration. Total Length stays 25. go test + go vet clean. (sess-20260809-1420-e9d3d7f8)

## 2026-08-06

- Added GitHub Actions CI (go vet + go test). Not yet triggerable -- no GitHub remote exists for this repo yet (same gap GOLDENBAND had at its own S144-01).
- Initial version. SKULDMARK-25: a 25-character instrument identifier
  (`EIN` + 4-char MIC + 10-char padded symbol + 7-digit CIK + 1 checksum
  char), `Encode`/`Decode`/`Validate`, full test coverage including
  checksum-corruption detection. Public domain (Unlicense). Standalone
  module, no dependency on any other repo in the monorepo.
