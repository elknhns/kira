//go:build !(js && wasm)

package engine

import (
	"bytes"
	"encoding/json"
)

// ProjectJSON: JSON masuk, JSON keluar. Dipakai sisi native (API, test). WASM membaca
// input langsung dari objek JS (cmd/wasm) lalu memakai encoder yang sama (AppendJSON).
// Field yang tidak dikenal ditolak supaya salah ketik ketahuan.
func ProjectJSON(input []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err != nil {
		return nil, invalid(err.Error())
	}
	res, err := Project(in)
	if err != nil {
		return nil, err
	}
	return res.AppendJSON(nil), nil
}

// MonteCarloJSON: seperti ProjectJSON untuk MCInput ({"input":…,"paths":…,"seed":…,"volatility":…}).
func MonteCarloJSON(input []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.DisallowUnknownFields()
	var mc MCInput
	if err := dec.Decode(&mc); err != nil {
		return nil, invalid(err.Error())
	}
	res, err := MonteCarlo(mc)
	if err != nil {
		return nil, err
	}
	return res.AppendJSON(nil), nil
}

func (m *Month) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := ParseMonth(s)
	if err != nil {
		return err
	}
	*m = v
	return nil
}

func (m Month) MarshalJSON() ([]byte, error) { return appendMonth(nil, m), nil }
