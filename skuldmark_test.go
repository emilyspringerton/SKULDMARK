package skuldmark

import "testing"

func TestEncodeDecodeRoundTrip(t *testing.T) {
	cases := []Instrument{
		{MIC: "XNAS", Symbol: "AAPL", CIK: 320193},
		{MIC: "XNYS", Symbol: "CAT", CIK: 18230},
		{MIC: "xnys", Symbol: "brk.b", CIK: 1067983},
	}
	for _, in := range cases {
		id, err := Encode(in)
		if err != nil {
			t.Fatalf("Encode(%+v): %v", in, err)
		}
		if len(id) != Length {
			t.Fatalf("Encode(%+v) = %q, len %d, want %d", in, id, len(id), Length)
		}
		if err := Validate(id); err != nil {
			t.Fatalf("Validate(%q): %v", id, err)
		}
		out, err := Decode(id)
		if err != nil {
			t.Fatalf("Decode(%q): %v", id, err)
		}
		if out.CIK != in.CIK {
			t.Errorf("Decode(%q).CIK = %d, want %d", id, out.CIK, in.CIK)
		}
	}
}

func TestChecksumCatchesCorruption(t *testing.T) {
	id, err := Encode(Instrument{MIC: "XNAS", Symbol: "AAPL", CIK: 320193})
	if err != nil {
		t.Fatal(err)
	}
	corrupted := []byte(id)
	corrupted[10] = 'Z'
	if corrupted[10] == id[10] {
		corrupted[10] = 'Y'
	}
	if err := Validate(string(corrupted)); err == nil {
		t.Fatalf("Validate accepted a corrupted identifier: %q -> %q", id, corrupted)
	}
}

func TestEncodeRejectsOversizedCIK(t *testing.T) {
	_, err := Encode(Instrument{MIC: "XNAS", Symbol: "AAPL", CIK: 10000000000})
	if err == nil {
		t.Fatal("Encode should reject a CIK that doesn't fit in 10 digits")
	}
}

func TestEncodeAcceptsFullWidthCIK(t *testing.T) {
	// The SEC's own formally specified ceiling (up to 10 digits) must fit,
	// not just whatever's issued today — this is the whole point of v1's
	// CIK-10/SYMBOL-7 swap over v0's CIK-7/SYMBOL-10.
	id, err := Encode(Instrument{MIC: "XNAS", Symbol: "AAPL", CIK: 9999999999})
	if err != nil {
		t.Fatalf("Encode should accept a 10-digit CIK: %v", err)
	}
	out, err := Decode(id)
	if err != nil {
		t.Fatalf("Decode(%q): %v", id, err)
	}
	if out.CIK != 9999999999 {
		t.Errorf("Decode(%q).CIK = %d, want 9999999999", id, out.CIK)
	}
}

func TestEncodeRejectsBadMIC(t *testing.T) {
	_, err := Encode(Instrument{MIC: "NAS", Symbol: "AAPL", CIK: 1})
	if err == nil {
		t.Fatal("Encode should reject a MIC that isn't exactly 4 chars")
	}
}

func TestEncodeRejectsOversizedSymbol(t *testing.T) {
	_, err := Encode(Instrument{MIC: "XNAS", Symbol: "WAYTOOLONGATICKER", CIK: 1})
	if err == nil {
		t.Fatal("Encode should reject a symbol longer than 7 chars after normalization")
	}
}

func TestValidateRejectsWrongLength(t *testing.T) {
	if err := Validate("EINXNAS"); err == nil {
		t.Fatal("Validate should reject a short string")
	}
}

// The CIK below is an example, not any real company's.
func TestUnlistedToListed(t *testing.T) {
	pre, err := EncodeUnlisted(1234567)
	if err != nil {
		t.Fatal(err)
	}
	if len(pre) != Length || pre != "EINXXXXXXXXXXX0001234567"+string(checksum("EINXXXXXXXXXXX0001234567")) {
		t.Fatalf("unlisted id = %q", pre)
	}
	if err := Validate(pre); err != nil || !IsUnlisted(pre) {
		t.Fatalf("unlisted id must validate and read as unlisted: %v", err)
	}
	inst, err := Decode(pre)
	if err != nil || inst.MIC != UnlistedMIC || inst.Symbol != "" || inst.CIK != 1234567 {
		t.Fatalf("decode unlisted: %+v %v", inst, err)
	}
	post, err := Encode(Instrument{MIC: "XNAS", Symbol: "EXMP", CIK: 1234567})
	if err != nil {
		t.Fatal(err)
	}
	if IsUnlisted(post) {
		t.Fatal("a listed id is not unlisted")
	}
	if same, err := SameIssuer(pre, post); err != nil || !same {
		t.Fatalf("the pre-IPO and listed ids name one issuer: %v %v", same, err)
	}
	other, _ := Encode(Instrument{MIC: "XNAS", Symbol: "EXMP", CIK: 7654321})
	if same, _ := SameIssuer(pre, other); same {
		t.Fatal("a different CIK is a different issuer")
	}
	if _, err := SameIssuer(pre, "EINXNASAAPLXXX0000320193Z"); err == nil {
		t.Fatal("SameIssuer must refuse an invalid identifier")
	}
	if _, err := EncodeUnlisted(0); err == nil {
		t.Fatal("CIK 0 must be refused")
	}
	if _, err := EncodeUnlisted(12345678901); err == nil {
		t.Fatal("an 11-digit CIK must be refused")
	}
}
