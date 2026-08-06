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
EIN  XNAS  AAPLXXXXXX  0320193  A
 3  +  4  +    10     +   7    + 1  = 25
prefix MIC  symbol(padded)  CIK  check
```

(That's the real encoding of AAPL / XNAS / CIK 320193 — `EINXNASAAPLXXXXXX0320193A`.)

- `EIN` — literal prefix.
- MIC — 4-char ISO 10383 Market Identifier Code (`XNAS`, `XNYS`, ...), a real
  standard, not invented here.
- Symbol — ticker, uppercased, `.`/`-` stripped, right-padded with `X` to 10.
- CIK — SEC Central Index Key, zero-padded to 7 digits.
- Check — 1 base-36 checksum character over the preceding 24.

## Known limitation (stated, not hidden)

The SEC's own CIK documentation specifies CIK as up to 10 digits. No CIK
issued as of this writing exceeds 7 digits, so 7 digits is enough today, but
it is a real ceiling of this format, not a guarantee. `Encode` returns an
error rather than silently truncating if a CIK doesn't fit — a future SEC
allocation past 9,999,999 would need a v2 layout, not a bug fix.

`Decode`'s symbol recovery is lossy for real tickers that end in `X`
(stripped padding is indistinguishable from a genuine trailing `X`) — noted
in the package doc, not solved, since the padding character had to be
something.

## Usage

```go
id, err := skuldmark.Encode(skuldmark.Instrument{
    MIC:    "XNAS",
    Symbol: "AAPL",
    CIK:    320193,
})
// id == "EINXNASAAPLXXXXXX0320193A"

err = skuldmark.Validate(id)

inst, err := skuldmark.Decode(id)
```

This module has no dependency on any other repo in this monorepo. It does not
import `PRRJECT_FATBABY/internal/identity` (Go's `internal/` visibility rules
wouldn't allow that across module boundaries anyway) — a caller in that
pipeline adapts `identity.SecurityRef` into `skuldmark.Instrument` at its own
call site if it wants to mint identifiers.

## Status

A standalone format + reference implementation. Not yet wired into any real
pipeline — no code anywhere mints or stores a SKULDMARK-25 today. That's the
natural next step if this is adopted, not assumed here.
