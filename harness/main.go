package main

import (
	"bufio"
	"compress/gzip"
	"flag"
	"io"
	"strings"
	"fmt"
	"os"
	"reflect"
	"time"

	"dscModel/benchmark/zstand"
	"dscModel/dictionary"
	"dscModel/model/compresses/fastlz"
	"dscModel/model/compresses/lz4"
	"dscModel/model/compresses/miniz"
	"dscModel/model/compresses/snappy"
	cfdsc "dscModel/instance/cbor_fastlz_dsc"
	czdsc "dscModel/instance/cbor_zstd_dsc"
	cldsc "dscModel/instance/cbor_lz4_dsc"
	clhdsc "dscModel/instance/cbor_lz4hc_dsc"
	cmdsc "dscModel/instance/cbor_miniz_dsc"
	csdsc "dscModel/instance/cbor_snappy_dsc"
	mfdsc "dscModel/instance/msgpack_fastlz_dsc"
	mlhdsc "dscModel/instance/msgpack_lz4hc_dsc"
	mldsc "dscModel/instance/msgpack_lz4_dsc"
	mmdsc "dscModel/instance/msgpack_miniz_dsc"
	msdsc "dscModel/instance/msgpack_snappy_dsc"

	"github.com/goccy/go-json"
	"github.com/klauspost/compress/zstd"
)

// openMaybeGzip opens a plain or .gz file for streaming.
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

// 与 benchmark/openDatasetFile 完全一致：读一行 -> map -> goccy json.Marshal -> 用重序列化后的串
func loadDataset(path string) ([]string, int64, int, int) {
	file, closeFn, err := openMaybeGzip(path)
	if err != nil {
		panic(err)
	}
	defer closeFn()
	dataset := make([]string, 0, 400000)
	var total int64
	maxB, minB := 0, -1
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			continue
		}
		b, err := json.Marshal(obj)
		if err != nil {
			continue
		}
		dataset = append(dataset, string(b))
		total += int64(len(b))
		if len(b) > maxB {
			maxB = len(b)
		}
		if minB == -1 || len(b) < minB {
			minB = len(b)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return dataset, total, minB, maxB
}

func eqJSON(a, b string) bool {
	var x, y interface{}
	if json.Unmarshal([]byte(a), &x) != nil {
		return false
	}
	if json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

type result struct {
	name      string
	n         int
	spa, t, r float64
	tps, trr  float64
}

func report(name string, n int, before, after int64, cNs, dNs int64, ok bool) result {
	bMB := float64(before) / (1024 * 1024)
	aMB := float64(after) / (1024 * 1024)
	tS := float64(cNs+dNs) / 1e9
	res := result{name: name, n: n}
	res.spa = (bMB - aMB) / bMB * 100
	res.t = tS
	res.r = bMB / aMB
	res.tps = bMB / tS
	res.trr = res.tps / res.r
	fmt.Printf("RESULT\t%s\tn=%d\tSpaSaving=%.2f%%\tTime=%.2fs\tRatio=%.2f\tAvgTPS=%.2fMB/s\tTRR=%.2f\tverified=%v\n",
		name, n, res.spa, res.t, res.r, res.tps, res.trr, ok)
	return res
}

func loadMaps(path string) []map[string]interface{} {
	f, closeFn, err := openMaybeGzip(path)
	if err != nil { panic(err) }
	defer closeFn()
	res := make([]map[string]interface{}, 0, 400000)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" { continue }
		var o map[string]interface{}
		if json.Unmarshal([]byte(line), &o) == nil { res = append(res, o) }
	}
	return res
}

func main() {
	dsPath := flag.String("ds", "data/sample_1k.jsonl", "dataset path (jsonl)")
	trainDS := flag.String("trainds", "", "training dataset path for DSC dictionary (default: same as ds)")
	limit := flag.Int("limit", 0, "only first N rows (0 = all)")
	method := flag.String("method", "cf_dsc", "cf_dsc|cz_dsc|cz_dsc_nodict|clh_dsc|cs_dsc|cm_dsc|lz4|lz4hc|miniz|fastlz|snappy|none|zstd_orig|zstd_fixed|zstd_fixed_nodict")
	dictPath := flag.String("dict", "", "zstd dictionary file (for zstd_* methods)")
	zdictPath := flag.String("zdict", "", "zstd dictionary file trained on DSC+CBOR bytes (for cz_dsc)")
	raw := flag.Bool("raw", false, "use raw line as-is instead of re-marshaled JSON (only for zstd/fastlz etc.)")
	flag.Parse()

	ds, total, minB, maxB := loadDataset(*dsPath)
	n := len(ds)
	if *limit > 0 && *limit < n {
		ds = ds[:*limit]
		n = *limit
		total = 0
		minB, maxB = -1, -1
		for _, s := range ds {
			total += int64(len(s))
			if len(s) > maxB {
				maxB = len(s)
			}
			if minB == -1 || len(s) < minB {
				minB = len(s)
			}
		}
	}
	fmt.Printf("DATASET\trows=%d\ttotalBytes=%d\ttotalMiB=%.2f\tavg=%.2f\tmin=%d\tmax=%d\n",
		len(ds), total, float64(total)/(1024*1024), float64(total)/float64(len(ds)), minB, maxB)
	if *raw {
		// reload raw lines (no re-marshal) for comparison
		f, _ := os.Open(*dsPath)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
		ds = ds[:0]
		for sc.Scan() {
			ds = append(ds, sc.Text())
			if *limit > 0 && len(ds) >= *limit {
				break
			}
		}
		f.Close()
		n = len(ds)
		var t2 int64
		for _, s := range ds {
			t2 += int64(len(s))
		}
		fmt.Printf("RAW\trows=%d\tbytes=%d\tMiB=%.2f\tavg=%.2f\n", n, t2, float64(t2)/(1024*1024), float64(t2)/float64(n))
	}

	startAll := time.Now()
	var before, after, cNs, dNs int64
	okAll := true

	runDSC := func(name string, comp func(string, map[string]int) ([]byte, error), decomp func([]byte, map[string]int) (string, error)) {
		var dict map[string]int
		var err error
		if *trainDS != "" {
			dict, err = dictionary.GetDictionary(loadMaps(*trainDS), 1)
			fmt.Printf("DICT_SOURCE	train=%s\n", *trainDS)
		} else {
			dict, err = dictionary.GetDictionary(loadMaps(*dsPath), 1)
			fmt.Printf("DICT_SOURCE	train=<same as ds>\n")
		}
		if err != nil {
			panic(err)
		}
		fmt.Printf("DICT\tentries=%d\n", len(dict))
		for _, s := range ds {
			t0 := time.Now()
			c, err := comp(s, dict)
			t1 := time.Now()
			if err != nil {
				panic(err)
			}
			d, err := decomp(c, dict)
			t2 := time.Now()
			if err != nil {
				panic(err)
			}
			cNs += t1.Sub(t0).Nanoseconds()
			dNs += t2.Sub(t1).Nanoseconds()
			before += int64(len(s))
			after += int64(len(c))
			if !eqJSON(s, d) {
				okAll = false
			}
		}
		report(name, n, before, after, cNs, dNs, okAll)
	}

	runLoss := func(name string, comp func([]byte) ([]byte, error), decomp func([]byte) ([]byte, error)) {
		for _, s := range ds {
			t0 := time.Now()
			c, err := comp([]byte(s))
			t1 := time.Now()
			if err != nil {
				panic(err)
			}
			d, err := decomp(c)
			t2 := time.Now()
			if err != nil {
				panic(err)
			}
			cNs += t1.Sub(t0).Nanoseconds()
			dNs += t2.Sub(t1).Nanoseconds()
			before += int64(len(s))
			after += int64(len(c))
			if string(d) != s {
				okAll = false
			}
		}
		report(name, n, before, after, cNs, dNs, okAll)
	}
	_ = runDSC
	_ = runLoss

	switch *method {
	case "cf_dsc":
		runDSC("cf_dsc", cfdsc.Compress, cfdsc.Decompress)
	case "cz_dsc", "cz_dsc_nodict":
		var keyDict map[string]int
		var err error
		if *trainDS != "" {
			keyDict, err = dictionary.GetDictionary(loadMaps(*trainDS), 1)
			fmt.Printf("DICT_SOURCE\ttrain=%s\n", *trainDS)
		} else {
			keyDict, err = dictionary.GetDictionary(loadMaps(*dsPath), 1)
			fmt.Printf("DICT_SOURCE\ttrain=<same as ds>\n")
		}
		if err != nil {
			panic(err)
		}
		fmt.Printf("DICT\tentries=%d\n", len(keyDict))
		var zdictBytes []byte
		label := "cz_dsc_nodict"
		if *method == "cz_dsc" {
			zdictBytes, err = os.ReadFile(*zdictPath)
			if err != nil {
				panic(err)
			}
			label = "cz_dsc(" + *zdictPath + ")"
			fmt.Printf("ZDICT\tfile=%s\tsize=%d\n", *zdictPath, len(zdictBytes))
		} else {
			fmt.Printf("ZDICT\tfile=<none>\tsize=0\n")
		}
		codec, err := czdsc.New(keyDict, zdictBytes)
		if err != nil {
			panic(err)
		}
		defer codec.Close()
		for _, s := range ds {
			t0 := time.Now()
			c, err := codec.Compress(s)
			t1 := time.Now()
			if err != nil {
				panic(err)
			}
			d, err := codec.Decompress(c)
			t2 := time.Now()
			if err != nil {
				panic(err)
			}
			cNs += t1.Sub(t0).Nanoseconds()
			dNs += t2.Sub(t1).Nanoseconds()
			before += int64(len(s))
			after += int64(len(c))
			if !eqJSON(s, d) {
				okAll = false
			}
		}
		report(label, n, before, after, cNs, dNs, okAll)
		fmt.Printf("SPLIT\tcompress=%.3fs\tdecompress=%.3fs\tavg_comp_us=%.2f\tavg_decomp_us=%.2f\n",
			float64(cNs)/1e9, float64(dNs)/1e9, float64(cNs)/float64(n)/1000, float64(dNs)/float64(n)/1000)
	case "clh_dsc":
		runDSC("clh_dsc", clhdsc.Compress, clhdsc.Decompress)
	case "cs_dsc":
		runDSC("cs_dsc", csdsc.Compress, csdsc.Decompress)
	case "cm_dsc":
		runDSC("cm_dsc", cmdsc.Compress, cmdsc.Decompress)
	case "cl_dsc":
		runDSC("cl_dsc", cldsc.Compress, cldsc.Decompress)
	case "mf_dsc":
		runDSC("mf_dsc", mfdsc.Compress, mfdsc.Decompress)
	case "ms_dsc":
		runDSC("ms_dsc", msdsc.Compress, msdsc.Decompress)
	case "mlh_dsc":
		runDSC("mlh_dsc", mlhdsc.Compress, mlhdsc.Decompress)
	case "mm_dsc":
		runDSC("mm_dsc", mmdsc.Compress, mmdsc.Decompress)
	case "ml_dsc":
		runDSC("ml_dsc", mldsc.Compress, mldsc.Decompress)
	case "miniz":
		runLoss("miniz", miniz.Compress, miniz.Decompress)
	case "fastlz":
		runLoss("fastlz", fastlz.Compress, fastlz.Decompress)
	case "snappy":
		runLoss("snappy", snappy.Compress, snappy.Decompress)
	case "lz4":
		runLoss("lz4", lz4.Compress, lz4.Decompress)
	case "lz4hc":
		runLoss("lz4hc", lz4.CompressHC, lz4.DecompressHC)
	case "none":
		runLoss("none", func(b []byte) ([]byte, error) { return b, nil }, func(b []byte) ([]byte, error) { return b, nil })
	case "zstd_orig":
		// 原样复刻 benchmark/zstand 的每包重建 encoder/decoder
		dict, err := os.ReadFile(*dictPath)
		if err != nil {
			panic(err)
		}
		for _, s := range ds {
			t0 := time.Now()
			c, err := zstand.Compress(s, dict)
			t1 := time.Now()
			if err != nil {
				panic(err)
			}
			d, err := zstand.Decompress(c, dict)
			t2 := time.Now()
			if err != nil {
				panic(err)
			}
			cNs += t1.Sub(t0).Nanoseconds()
			dNs += t2.Sub(t1).Nanoseconds()
			before += int64(len(s))
			after += int64(len(c))
			if !eqJSON(s, string(d)) {
				okAll = false
			}
		}
		report("zstd_orig("+*dictPath+")", n, before, after, cNs, dNs, okAll)
	case "zstd_fixed", "zstd_fixed_nodict":
		// 只创建一次 encoder/decoder 并复用
		var enc *zstd.Encoder
		var dec *zstd.Decoder
		var err error
		if *method == "zstd_fixed" {
			dict, e := os.ReadFile(*dictPath)
			if e != nil {
				panic(e)
			}
			fmt.Printf("ZDICT\tfile=%s\tsize=%d\n", *dictPath, len(dict))
			enc, err = zstd.NewWriter(nil, zstd.WithEncoderDict(dict))
			if err != nil {
				panic(err)
			}
			dec, err = zstd.NewReader(nil, zstd.WithDecoderDicts(dict))
		} else {
			enc, err = zstd.NewWriter(nil)
			dec, err = zstd.NewReader(nil)
		}
		if err != nil {
			panic(err)
		}
		defer enc.Close()
		defer dec.Close()
		for _, s := range ds {
			t0 := time.Now()
			c := enc.EncodeAll([]byte(s), nil)
			t1 := time.Now()
			d, err := dec.DecodeAll(c, nil)
			t2 := time.Now()
			if err != nil {
				panic(err)
			}
			cNs += t1.Sub(t0).Nanoseconds()
			dNs += t2.Sub(t1).Nanoseconds()
			before += int64(len(s))
			after += int64(len(c))
			if !eqJSON(s, string(d)) {
				okAll = false
			}
		}
		report("zstd_fixed("+*dictPath+")", n, before, after, cNs, dNs, okAll)
	default:
		fmt.Println("unknown method")
	}
	fmt.Printf("TOTAL_WALL=%.1fs\n", time.Since(startAll).Seconds())
}
