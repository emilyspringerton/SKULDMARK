// Package skuldmark implements the SKULDMARK-25 instrument identifier: a fixed
// 25-character, checksum-verified identifier for a tradeable instrument, built
// entirely from real, existing public identifiers rather than an arbitrary
// serial number.
//
// Layout (25 bytes, all fields fixed-width, no separators):
//
//		EIN  <MIC 4>  <SYMBOL 7>  <CIK 10>  <CHECK 1>
//		 3  +   4    +    7      +   10    +   1     = 25
//
//	  - "EIN"    literal prefix (EINHORN_INDUSTRIAL).
//	  - MIC      4-char ISO 10383 Market Identifier Code (e.g. "XNAS", "XNYS").
//	  - SYMBOL   ticker symbol, uppercased, right-padded with 'X' to 7 chars.
//	    '.'/'-' class-share separators are stripped (not valid in this field).
//	    7 chars comfortably covers every real listed US ticker, even the
//	    longest OTC/warrant-suffixed symbols.
//	  - CIK      SEC Central Index Key, zero-padded to 10 digits — the SEC's
//	    own formally specified maximum width (see EDGAR's CIK FAQ), not just
//	    what's issued today (no CIK issued as of this writing exceeds 7
//	    digits, but this format doesn't gamble on that staying true).
//	  - CHECK    1 checksum char over the preceding 24, base36.
//
// Format version: this is v1 of the layout (SYMBOL 7 / CIK 10). The
// initial 2026-08-06 release (SYMBOL 10 / CIK 7, "v0" — never tagged, no
// external consumer ever depended on it) under-provisioned CIK relative to
// the SEC's real spec while over-provisioning SYMBOL well past any real
// ticker's length; founder, 2026-08-09: "we currently pad the ticker to 10
// which is way more than enough but we dont pad the cik to 10 even though
// we are aware that CIK could be up to 10... we need to pad the cik to 10
// with x's or whatever and we only need to pad the ticker to 7." Fixed here
// before any real identifier was ever issued against the v0 layout, so this
// is a straight correction, not a migration — Decode has no way to tell
// which layout produced a given string (both are 25 bytes with no version
// marker), which is fine precisely because v0 was never actually used.
package skuldmark

import (
	"fmt"
	"strings"
)

const (
	prefix    = "EIN"
	prefixLen = 3
	micLen    = 4
	symbolLen = 7
	cikLen    = 10
	checkLen  = 1

	// Length is the total width of a SKULDMARK-25 identifier.
	Length = prefixLen + micLen + symbolLen + cikLen + checkLen // 25
)

const checkAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Instrument is the minimal set of fields SKULDMARK-25 encodes. It
// deliberately does not depend on any other module's internal types —
// callers (e.g. PRRJECT_FATBABY's identity.SecurityRef) adapt into this at
// their own call site.
type Instrument struct {
	MIC    string // ISO 10383 Market Identifier Code, e.g. "XNAS"
	Symbol string // ticker symbol, e.g. "BRK.B"
	CIK    uint64 // SEC Central Index Key
}

// Encode produces a SKULDMARK-25 identifier for the given instrument.
func Encode(i Instrument) (string, error) {
	mic := strings.ToUpper(strings.TrimSpace(i.MIC))
	if len(mic) != micLen {
		return "", fmt.Errorf("skuldmark: MIC must be exactly %d chars, got %q", micLen, i.MIC)
	}
	if !isAlnum(mic) {
		return "", fmt.Errorf("skuldmark: MIC must be alphanumeric, got %q", i.MIC)
	}

	sym := normalizeSymbol(i.Symbol)
	if len(sym) == 0 {
		return "", fmt.Errorf("skuldmark: symbol is empty after normalization: %q", i.Symbol)
	}
	if len(sym) > symbolLen {
		return "", fmt.Errorf("skuldmark: symbol %q is longer than %d chars after normalization", i.Symbol, symbolLen)
	}
	sym = sym + strings.Repeat("X", symbolLen-len(sym))

	cik := fmt.Sprintf("%d", i.CIK)
	if len(cik) > cikLen {
		return "", fmt.Errorf("skuldmark: CIK %d does not fit in %d digits (see package doc)", i.CIK, cikLen)
	}
	cik = strings.Repeat("0", cikLen-len(cik)) + cik

	body := prefix + mic + sym + cik
	return body + string(checksum(body)), nil
}

// UnlistedMIC is ISO 10383's own code for "no market (e.g. unlisted)". A company with no exchange listing -- a private
// company that has filed with the SEC (a Form D raise, an S-1 for an IPO), an issuer between listings -- is identified
// by its CIK under this MIC, with no symbol.
const UnlistedMIC = "XXXX"

// EncodeUnlisted gives an unlisted company its identifier from its SEC CIK alone:
// "EIN" + "XXXX" + "XXXXXXX" (no symbol) + the 10-digit CIK + check. When the company lists, Encode with its real MIC
// and ticker gives the listed identifier; SameIssuer links the two (founder, 2026-11-15: "ensure we have primitives for
// tracking unlisted tickers especially as they transition unlisted to listed"). A company the SEC has not given a CIK
// yet cannot be identified: CIK 0 is an error, never a placeholder.
func EncodeUnlisted(cik uint64) (string, error) {
	if cik == 0 {
		return "", fmt.Errorf("skuldmark: an unlisted company is identified by its SEC CIK, and 0 is not one")
	}
	c := fmt.Sprintf("%d", cik)
	if len(c) > cikLen {
		return "", fmt.Errorf("skuldmark: CIK %d does not fit in %d digits (see package doc)", cik, cikLen)
	}
	body := prefix + UnlistedMIC + strings.Repeat("X", symbolLen) + strings.Repeat("0", cikLen-len(c)) + c
	return body + string(checksum(body)), nil
}

// IsUnlisted reports whether id is a valid identifier for an unlisted company (MIC XXXX).
func IsUnlisted(id string) bool {
	return Validate(id) == nil && id[prefixLen:prefixLen+micLen] == UnlistedMIC
}

// SameIssuer reports whether two valid identifiers name the same SEC issuer (the same CIK) -- e.g. a company's
// unlisted identifier from before its IPO and its listed one after, or one company's two share classes.
func SameIssuer(a, b string) (bool, error) {
	if err := Validate(a); err != nil {
		return false, err
	}
	if err := Validate(b); err != nil {
		return false, err
	}
	at := a[prefixLen+micLen+symbolLen : prefixLen+micLen+symbolLen+cikLen]
	bt := b[prefixLen+micLen+symbolLen : prefixLen+micLen+symbolLen+cikLen]
	return at == bt, nil
}

// Decode parses a SKULDMARK-25 identifier back into its fields, verifying the
// checksum. It does not re-derive the original unpadded symbol length — the
// padding character 'X' is stripped from the right, which is lossy if the
// real symbol itself ends in 'X' (e.g. "TSX"); Decode returns the padded form
// as Symbol in that case. Callers that need the exact original symbol should
// keep it alongside the identifier, not round-trip it through Decode alone.
func Decode(id string) (Instrument, error) {
	if err := Validate(id); err != nil {
		return Instrument{}, err
	}
	mic := id[prefixLen : prefixLen+micLen]
	sym := strings.TrimRight(id[prefixLen+micLen:prefixLen+micLen+symbolLen], "X")
	cikStr := id[prefixLen+micLen+symbolLen : prefixLen+micLen+symbolLen+cikLen]

	var cik uint64
	if _, err := fmt.Sscanf(cikStr, "%d", &cik); err != nil {
		return Instrument{}, fmt.Errorf("skuldmark: invalid CIK digits %q: %w", cikStr, err)
	}

	return Instrument{MIC: mic, Symbol: sym, CIK: cik}, nil
}

// Validate reports whether id is a structurally and checksum-valid
// SKULDMARK-25 identifier.
func Validate(id string) error {
	if len(id) != Length {
		return fmt.Errorf("skuldmark: identifier must be exactly %d chars, got %d", Length, len(id))
	}
	if id[:prefixLen] != prefix {
		return fmt.Errorf("skuldmark: missing %q prefix", prefix)
	}
	body, want := id[:Length-checkLen], id[Length-checkLen:]
	got := string(checksum(body))
	if got != want {
		return fmt.Errorf("skuldmark: checksum mismatch (want %s, got %s)", want, got)
	}
	return nil
}

func checksum(body string) byte {
	var sum int
	for i := 0; i < len(body); i++ {
		sum += int(body[i])
	}
	return checkAlphabet[sum%len(checkAlphabet)]
}

func normalizeSymbol(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.NewReplacer(".", "", "-", "", " ", "").Replace(s)
	return s
}

func isAlnum(s string) bool {
	for _, r := range s {
		if !((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}
