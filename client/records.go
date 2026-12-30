package client

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const recordDomain = "BlockPharmaceutical record v1"

// SealedRecord is a private record with the salt that hides it. Only
// Commitment may go on the chain. The file itself stays with its owner.
type SealedRecord struct {
	Record     json.RawMessage `json:"record"`
	Salt       common.Hash     `json:"salt"`
	Commitment common.Hash     `json:"commitment"`
}

// Seal commits to a JSON object with a fresh random salt. The salt is what
// stops anyone guessing names or dates of birth from the public hash.
func Seal(record []byte) (SealedRecord, error) {
	canonical, err := canonicalJSON(record)
	if err != nil {
		return SealedRecord{}, err
	}
	r := SealedRecord{Record: canonical}
	if _, err := rand.Read(r.Salt[:]); err != nil {
		return SealedRecord{}, err
	}
	r.Commitment = commit(r.Salt, canonical)
	return r, nil
}

// Check reports whether the record and salt match the commitment.
func (r SealedRecord) Check() error {
	canonical, err := canonicalJSON(r.Record)
	if err != nil {
		return err
	}
	if r.Salt == (common.Hash{}) {
		return errors.New("record has no salt")
	}
	if commit(r.Salt, canonical) != r.Commitment {
		return errors.New("record does not match its commitment")
	}
	return nil
}

func commit(salt common.Hash, canonical []byte) common.Hash {
	return crypto.Keccak256Hash([]byte(recordDomain), salt[:], canonical)
}

// canonicalJSON re-encodes an object with sorted keys and no spacing.
func canonicalJSON(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v map[string]any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("record must be a JSON object: %w", err)
	}
	if len(v) == 0 {
		return nil, errors.New("record is empty")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the record")
	}
	return json.Marshal(v)
}

// WritePrivate writes JSON readable by the owner only and never overwrites.
func WritePrivate(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(append(raw, '\n'))
	return errors.Join(werr, f.Close())
}

// ReadJSON decodes a JSON file.
func ReadJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// ProductID identifies a drug product by its public National Drug Code.
func ProductID(ndc string) common.Hash {
	return crypto.Keccak256Hash([]byte("ndc:" + strings.TrimSpace(ndc)))
}

// SerialHash hashes a package serial number.
func SerialHash(serial string) common.Hash {
	return crypto.Keccak256Hash([]byte("serial:" + strings.TrimSpace(serial)))
}

// SealedFile commits to a file of any type, such as photos or a lab report.
type SealedFile struct {
	File       string      `json:"file"`
	Salt       common.Hash `json:"salt"`
	Commitment common.Hash `json:"commitment"`
}

// SealFile commits to a file's contents with a fresh salt and stores the salt
// next to it. If that was done before, the stored commitment is checked and reused.
func SealFile(path string) (SealedFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return SealedFile{}, err
	}
	side := path + ".commitment.json"
	var s SealedFile
	if err := ReadJSON(side, &s); err == nil {
		if commit(s.Salt, data) != s.Commitment {
			return s, fmt.Errorf("%s has changed since %s was written", path, side)
		}
		return s, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return s, err
	}
	s.File = filepath.Base(path)
	if _, err := rand.Read(s.Salt[:]); err != nil {
		return s, err
	}
	s.Commitment = commit(s.Salt, data)
	return s, WritePrivate(side, s)
}
