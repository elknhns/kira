//go:build !(js && wasm)

package engine

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Encoder buatan sendiri (dipakai WASM) harus identik dengan encoding/json atas struct yang sama.
func TestAppendJSONMatchesEncodingJSON(t *testing.T) {
	inputs, _ := filepath.Glob("testdata/fixtures/*.input.json")
	for _, path := range inputs {
		raw, _ := os.ReadFile(path)
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			t.Fatal(err)
		}
		res, err := Project(in)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		if got := res.AppendJSON(nil); !bytes.Equal(got, want) {
			t.Errorf("%s:\n got %.200s\nwant %.200s", path, got, want)
		}
	}
}
