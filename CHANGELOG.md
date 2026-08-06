## 2026-08-06

- Initial version. SKULDMARK-25: a 25-character instrument identifier
  (`EIN` + 4-char MIC + 10-char padded symbol + 7-digit CIK + 1 checksum
  char), `Encode`/`Decode`/`Validate`, full test coverage including
  checksum-corruption detection. Public domain (Unlicense). Standalone
  module, no dependency on any other repo in the monorepo.
