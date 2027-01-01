package main

// Exports training samples for Zstd dictionary training in one of three input
// representations, so the effect of the dictionary's input domain can be measured:
//   - json     : compact JSON text (the input of zstd_fixed)
//   - cbor     : canonical CBOR bytes (no DSC key substitution)
//   - dsc_cbor : DSC key substitution + canonical CBOR bytes (the real input of CZ-DSC)
//
// Output format: repeated [uint32 little-endian length][sample bytes].

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	czdsc "dscModel/instance/cbor_zstd_dsc"
	"dscModel/dictionary"

	"github.com/goccy/go-json"
	"github.com/fxamacker/cbor/v2"
)

func openMaybeGzip(path string) (io.Reader, func(), error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return nil, nil, err
		}
		return gz, func() { gz.Close(); f.Close() }, nil
	}
	return f, func() { f.Close() }, nil
}

func loadMaps(path string) []map[string]interface{} {
	f, closeFn, err := openMaybeGzip(path)
	if err != nil {
		panic(err)
	}
	defer closeFn()
	res := make([]map[string]interface{}, 0, 400000)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var o map[string]interface{}
		if json.Unmarshal([]byte(line), &o) == nil {
			res = append(res, o)
		}
	}
	return res
}

func main() {
	ds := flag.String("ds", "", "training dataset (jsonl or jsonl.gz)")
	mode := flag.String("mode", "dsc_cbor", "json|cbor|dsc_cbor")
	out := flag.String("out", "", "output binary sample file")
	limit := flag.Int("limit", 100000, "max number of samples")
	flag.Parse()

	encMode, err := cbor.CanonicalEncOptions().EncMode()
	if err != nil {
		panic(err)
	}
	var codec *czdsc.Codec
	if *mode == "dsc_cbor" {
		keyDict, err := dictionary.GetDictionary(loadMaps(*ds), 1)
		if err != nil {
			panic(err)
		}
		codec, err = czdsc.New(keyDict, nil)
		if err != nil {
			panic(err)
		}
		defer codec.Close()
	}

	f, closeFn, err := openMaybeGzip(*ds)
	if err != nil {
		panic(err)
	}
	defer closeFn()
	fo, err := os.Create(*out)
	if err != nil {
		panic(err)
	}
	defer fo.Close()
	bw := bufio.NewWriter(fo)
	defer bw.Flush()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	var hdr [4]byte
	n := 0
	for sc.Scan() {
		if n >= *limit {
			break
		}
		line := sc.Text()
		var o map[string]interface{}
		if json.Unmarshal([]byte(line), &o) != nil {
			continue
		}
		var sample []byte
		switch *mode {
		case "json":
			sample, err = json.Marshal(o)
		case "cbor":
			sample, err = encMode.Marshal(czdsc.RawMap(o))
		case "dsc_cbor":
			sample, err = codec.SerializedBytes(string(mustJSON(o)))
		default:
			panic("unknown mode: " + *mode)
		}
		if err != nil || len(sample) == 0 || len(sample) > 1<<24 {
			continue
		}
		binary.LittleEndian.PutUint32(hdr[:], uint32(len(sample)))
		if _, err := bw.Write(hdr[:]); err != nil {
			panic(err)
		}
		if _, err := bw.Write(sample); err != nil {
			panic(err)
		}
		n++
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Printf("SAMPLES\tmode=%s\tds=%s\tn=%d\tout=%s\n", *mode, *ds, n, *out)
}

func mustJSON(o map[string]interface{}) []byte {
	b, err := json.Marshal(o)
	if err != nil {
		panic(err)
	}
	return b
}
