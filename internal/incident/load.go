package incident

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const MaxBundleBytes = 1 << 20

func Load(input io.Reader) (*Bundle, error) {
	data, err := io.ReadAll(io.LimitReader(input, MaxBundleBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read incident bundle: %w", err)
	}
	if len(data) > MaxBundleBytes {
		return nil, fmt.Errorf("incident bundle exceeds %d bytes", MaxBundleBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var bundle Bundle
	if err := decoder.Decode(&bundle); err != nil {
		return nil, fmt.Errorf("decode incident bundle: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("incident bundle contains trailing JSON")
	}
	if err := Validate(bundle); err != nil {
		return nil, err
	}
	return &bundle, nil
}
