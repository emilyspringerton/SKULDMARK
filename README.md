# SKULDMARK

A 25-character instrument identifier, built out of real, existing public
identifiers instead of an arbitrary serial number. Public domain (see
`LICENSE` — The Unlicense).

Named after Skuld, the Norn of what-is-yet-to-be — the thread an identifier
follows once it's cut.

## Why 25 characters

Asked directly: "can we make 25 character instrument identifiers?" The
existing real-world options don't land on 25 — ISIN is 12, CUSIP is 9, LEI is
20 — so 25 isn't a standard being replicated, it's a deliberate width chosen
to fit three real fields FatBaby's own pipeline already tracks
(`PRRJECT_FATBABY/internal/identity.SecurityRef`: exchange, symbol, CIK) with
room for a literal prefix and a checksum, and nothing left over:

```
EIN  XNAS  AAPLXXX  0000320193  Y
 3  +  4  +   7    +    10     + 1  = 25
prefix MIC  symbol(padded)  CIK  check
```

(That's the real encoding of AAPL / XNAS / CIK 320193 — `EINXNASAAPLXXX0000320193Y`.
Corrected 2026-08-14 — this example still showed the superseded v0 layout,
which `skuldmark.go`'s own doc comment already explains was fixed before any
real identifier was ever issued against it: SYMBOL 10 / CIK 7 under-provisioned
CIK relative to the SEC's own 10-digit spec, so the fields were swapped to
SYMBOL 7 / CIK 10. This README just hadn't been brought back in sync with that.)

- `EIN` — literal prefix.
- MIC — 4-char ISO 10383 Market Identifier Code (`XNAS`, `XNYS`, ...), a real
  standard, not invented here.
- Symbol — ticker, uppercased, `.`/`-` stripped, right-padded with `X` to 7.
- CIK — SEC Central Index Key, zero-padded to 10 digits (the SEC's own
  formally specified maximum width).
- Check — 1 base-36 checksum character over the preceding 24.

## Known limitation (stated, not hidden)

`Decode`'s symbol recovery is lossy for real tickers that end in `X` (stripped
padding is indistinguishable from a genuine trailing `X`) — noted in the
package doc, not solved, since the padding character had to be something.

## Unlisted companies (2026-11-15)

A company with no listing yet (a private company that has filed with the SEC, a company with an IPO on file) is identified
by its CIK under ISO 10383's own "no market (e.g. unlisted)" MIC, `XXXX`, with no symbol:

```go
pre, _ := skuldmark.EncodeUnlisted(1234567)          // "EINXXXXXXXXXXX0001234567" + check (example CIK)
skuldmark.IsUnlisted(pre)                             // true
post, _ := skuldmark.Encode(skuldmark.Instrument{MIC: "XNAS", Symbol: "EXMP", CIK: 1234567})
same, _ := skuldmark.SameIssuer(pre, post)            // true: the same company before and after its IPO
```

A company with no CIK cannot be identified (CIK 0 is refused): the SEC assigns one with the company's first filing (a
Form D, or the S-1 for an IPO). PRRJECT_FATBABY's `internal/listing` follows the transition itself.

## Usage

```go
id, err := skuldmark.Encode(skuldmark.Instrument{
    MIC:    "XNAS",
    Symbol: "AAPL",
    CIK:    320193,
})
// id == "EINXNASAAPLXXX0000320193Y"

err = skuldmark.Validate(id)

inst, err := skuldmark.Decode(id)
```

This module has no dependency on any other repo in this monorepo. It does not
import `PRRJECT_FATBABY/internal/identity` (Go's `internal/` visibility rules
wouldn't allow that across module boundaries anyway) — a caller in that
pipeline adapts `identity.SecurityRef` into `skuldmark.Instrument` at its own
call site if it wants to mint identifiers.

## Status

Wired into a real pipeline as of 2026-08-14: PRRJECT_FATBABY's
`internal/skuldmarkid` package adapts `identity.SecurityRef` into
`skuldmark.Instrument` (imported via a local `replace` directive in
PRRJECT_FATBABY's `go.mod`, not a workspace member of this monorepo's
`go.work` — SKULDMARK stays a standalone module). Two intake points mint IDs
today, both as early in the pipeline as the data exists to do so honestly:

- `secwatch` (SEC EDGAR filing discovery) — mints from the watchlist's own
  CIK + a real Exchange field cross-checked against SEC's own
  `company_tickers_exchange.json`.
- `prwatch` (PR Newswire discovery) — mints when a regex-extracted ticker
  happens to be on the watchlist (most aren't; prwatch covers the whole
  firehose, not just tracked tickers).

Both leave `SkuldmarkID` empty rather than guess when MIC/CIK/Symbol can't
all be resolved — see `internal/skuldmarkid`'s own doc comment. A real,
found-live data-quality gap surfaced in the process: two watchlist CIKs
(BLK, XOM) don't match the CIK SEC's own systems list as the actual trading
entity for those tickers, so those two are left unminted rather than wrong.
