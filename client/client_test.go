package client

import (
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAmounts(t *testing.T) {
	for in, want := range map[string]string{"12.50": "12500000", "0.02": "20000", ".5": "500000", "7": "7000000", "0": "0"} {
		got, err := ParseAmount(in, 6)
		if err != nil || got.String() != want {
			t.Errorf("ParseAmount(%q) = %v, %v; want %s", in, got, err, want)
		}
	}
	for _, in := range []string{"-1", "1e3", "1.0000001", "1.2.3", "abc", "0x10", "1_000"} {
		if got, err := ParseAmount(in, 6); err == nil {
			t.Errorf("ParseAmount(%q) = %s, want an error", in, got)
		}
	}
	for n, want := range map[int64]string{12_500_000: "12.5", 20_000: "0.02", 0: "0", -1_500_000: "-1.5"} {
		if got := FormatAmount(big.NewInt(n), 6); got != want {
			t.Errorf("FormatAmount(%d) = %q, want %q", n, got, want)
		}
	}
	if got := FormatAmount(big.NewInt(42), 0); got != "42" {
		t.Errorf("no decimals: %q", got)
	}
}

func TestSealedRecords(t *testing.T) {
	r1, err := Seal([]byte(`{"name":"A","dob":"1970-01-01"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := r1.Check(); err != nil {
		t.Fatal(err)
	}
	r2, _ := Seal([]byte(`{"name":"A","dob":"1970-01-01"}`))
	if r1.Commitment == r2.Commitment {
		t.Fatal("equal records must not share a commitment")
	}
	r1.Record = []byte("{ \"dob\": \"1970-01-01\",\n \"name\": \"A\" }")
	if err := r1.Check(); err != nil {
		t.Fatal("formatting should not matter:", err)
	}
	r1.Record = []byte(`{"dob":"1970-01-01","name":"B"}`)
	if r1.Check() == nil {
		t.Fatal("changed record accepted")
	}
	for _, bad := range []string{``, `[]`, `{}`, `{"a":1} x`, `"s"`} {
		if _, err := Seal([]byte(bad)); err == nil {
			t.Errorf("Seal(%q) succeeded", bad)
		}
	}
}

func TestPatientSwapDetected(t *testing.T) {
	a, _ := Seal([]byte(`{"name":"A"}`))
	other, _ := Seal([]byte(`{"name":"B"}`))
	s := SignedOrder{Order: Order{PatientCommitment: a.Commitment}, Patient: a}
	if err := s.CheckOffChain(); err != nil {
		t.Fatal(err)
	}
	s.Patient = other
	if s.CheckOffChain() == nil {
		t.Fatal("another patient's record accepted")
	}
}

func TestWritePrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.json")
	if err := WritePrivate(path, map[string]int{"a": 1}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("not private", info.Mode(), err)
	}
	if err := WritePrivate(path, 1); err == nil || !strings.Contains(err.Error(), "exists") {
		t.Fatal("overwrote a private file:", err)
	}
}
