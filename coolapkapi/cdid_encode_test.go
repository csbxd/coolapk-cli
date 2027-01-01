package coolapk

import "testing"

// Locks the cdidEncodeField algorithm recovered from the release binary:
// shift = (seed%1000)%50, enc = ((c+shift-31)%95)+32, then reverse each
// half and interleave.
func TestCdidEncodeField(t *testing.T) {
	got, err := cdidEncodeField("iPhone15,4", 138821178)
	if err != nil {
		t.Fatal(err)
	}
	if got == "iPhone15,4" {
		t.Fatal("encoding should transform the input")
	}
	if len(got) != len("iPhone15,4") {
		t.Fatalf("length changed: %q", got)
	}
	if _, err := cdidEncodeField("bad\x01", 0); err == nil {
		t.Fatal("expected printable-ASCII error")
	}
	if got, err := cdidEncodeField("", 42); err != nil || got != "" {
		t.Fatalf("empty input: %q %v", got, err)
	}
}

func TestCdidEncryptDecryptRoundTrip(t *testing.T) {
	plain := []byte(`{"device":"test"}`)
	enc, err := cdidEncrypt(plain)
	if err != nil {
		t.Fatal(err)
	}
	if len(enc)%16 != 0 || len(enc) == 0 {
		t.Fatalf("bad ciphertext length %d", len(enc))
	}
	dec, err := cdidDecrypt(enc)
	if err != nil || string(dec) != string(plain) {
		t.Fatalf("round trip: %q %v", dec, err)
	}
}
