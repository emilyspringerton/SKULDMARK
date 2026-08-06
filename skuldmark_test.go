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
	_, err := Encode(Instrument{MIC: "XNAS", Symbol: "AAPL", CIK: 10000000})
	if err == nil {
		t.Fatal("Encode should reject a CIK that doesn't fit in 7 digits")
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
		t.Fatal("Encode should reject a symbol longer than 10 chars after normalization")
	}
}

func TestValidateRejectsWrongLength(t *testing.T) {
	if err := Validate("EINXNAS"); err == nil {
		t.Fatal("Validate should reject a short string")
	}
}
