package cbor_zstd_dsc

import (
	"os"
	"testing"

	"github.com/goccy/go-json"
)

func sampleDict() map[string]int {
	return map[string]int{"temp": 0, "hum": 1, "ts": 2, "iccid": 3}
}

func TestRoundTripWithAndWithoutDict(t *testing.T) {
	msg := `{"temp":23.5,"hum":61,"ts":1732702881,"iccid":"89860474SGRYHAPZTUVT"}`
	for _, zdict := range [][]byte{nil, readTestDict(t)} {
		c, err := New(sampleDict(), zdict)
		if err != nil {
			t.Fatal(err)
		}
		comp, err := c.Compress(msg)
		if err != nil {
			t.Fatal(err)
		}
		back, err := c.Decompress(comp)
		if err != nil {
			t.Fatal(err)
		}
		var a, b interface{}
		if err := json.Unmarshal([]byte(msg), &a); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(back), &b); err != nil {
			t.Fatal(err)
		}
		if !equal(a, b) {
			t.Fatalf("round-trip mismatch: %s vs %s", msg, back)
		}
		serialized, err := c.SerializedBytes(msg)
		if err != nil {
			t.Fatal(err)
		}
		if len(serialized) == 0 || serialized[0] != 0xa4 {
			t.Fatalf("unexpected CBOR map header: %x", serialized)
		}
		c.Close()
	}
}

func readTestDict(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../../data/cz_dicts/dict_dsc_cbor.dict")
	if err != nil {
		t.Skip("trained dictionary not present:", err)
	}
	return b
}

func equal(a, b interface{}) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}
