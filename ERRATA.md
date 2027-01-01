# Errata — Corrections to the Published Paper

This document lists corrections and clarifications for:

- **Paper**: Sen Wang, Kongwei Zhu, *DSC: A Compression Algorithm for JSON Communication Data in IoT*, EIBDCT 2025, IET Conference Proceedings, DOI: [10.1049/icp.2025.2750](https://doi.org/10.1049/icp.2025.2750).

All compressor ratios reported in Table 1 (as well as the full 17-compressor benchmark suite in [`results/repro_results.txt`](results/repro_results.txt)) reproduce directly from this source tree. The items below document experimental configuration errors, reporting discrepancies, and post-publication clarifications.

---

## 1. Zstd Timing, Throughput, and Attribution (Configuration Error)

In the original `benchmark/zstand/zstd.go`, `zstd.NewWriter(nil, zstd.WithEncoderDict(dict))` and `zstd.NewReader(nil, zstd.WithDecoderDicts(dict))` were invoked **inside every packet call**, and the benchmark timer wrapped those calls. Across 346,252 messages, the reported `1175.18 s` predominantly measured repeated object construction and dictionary loading (~3.4 ms per packet), not Zstd compression speed.

| Metric (`data/dictionary_max.dict`, 7,108 B, 346,252 messages) | Published | Original wrapper re-run | Fixed (reused `Codec`) |
|---|---:|---:|---:|
| SpaSaving | 33.36% | 33.36% | **33.36% (unchanged)** |
| Ratio | 1.50 | 1.50 | 1.50 |
| Time | 1175.18 s | 780.78 s (ref. machine) | **3.78 s** |
| AvgTPS | 0.02 MB/s | 0.03 MB/s | **6.71 MB/s** |
| TRR | 0.01 | 0.02 | **4.47** |

**Required text corrections**:
- Replace Zstd `Time`, `AvgTPS`, and `TRR` in Table 1 with values measured using a reused encoder/decoder (`benchmark/zstand/zstd_fixed.go`).
- Remove the claim in §4 (p. 3) that dictionary-based algorithms like Z-Standard generally exhibit longer times and lower throughput; with encoder/decoder reuse, Zstd is faster than CF-DSC (`3.78 s` vs. `5.05 s`) with higher TRR (`4.47` vs. `1.80`).

Detailed analysis: [`docs/zstd-fix.md`](docs/zstd-fix.md).

**Post-publication clarification on Zstd dictionary quality**:
The 33.36% baseline reproduces the paper's original 7,108 B dictionary (`data/dictionary_max.dict`). Training a fresh 8 KB JSON Zstd dictionary via Python `zstandard` on an 80% training split of the same dataset reaches **64.94%** on the 20% unseen holdout set and **66.18% (Ratio 2.96)** on the full dataset (`results/cz_dsc_experiment.json`). Consequently, the "92% higher space saving over Z-Standard" figure applies strictly to the paper's bundled dictionary configuration rather than Zstd's theoretical upper bound; CF-DSC's durable architectural advantage is zero offline training and zero byte-level statistical dictionary synchronization.

---

## 2. Dataset Size Statistics (Raw File vs. Canonicalized Input)

- **Published text** (§4, p. 3): `346,252` messages, `30.51 MB`, max `189 B`, min `45 B`, avg `87.13 B` (mixing raw-line-with-LF totals/extrema with LF-excluded average).
- **Actual input fed to all compressors** (`openDatasetFile` unmarshals each line and re-marshals to compact, key-sorted JSON): **`25.36 MiB` (`26,591,109 B`), avg `76.80 B`, min `41 B`, max `165 B`**.
- **Correction**: Report `25.36 MiB / 76.80 B / 41–165 B` and disclose the JSON compact canonicalization step. Because all compressors received the exact same canonicalized input, relative rankings are unaffected.

---

## 3. Table Scope, Implementation Notes, and Minor Editorial Items

- **Table 1 scope**: Table 1 reports 7 selected rows (`CF-DSC`, `Z-Standard`, `LZ4HC`, `Snappy`, `FastLZ`, `Zlib`, `NoneCompress`). The full 17-compressor suite (including framed `LZ4` at `-4.63%` and 9 additional DSC variants) is archived in [`results/repro_results.txt`](results/repro_results.txt).
- **LZ4 vs. LZ4HC API mismatch**: `model/compresses/lz4/lz4.go` uses framed streaming `lz4.NewWriter` for `LZ4` (frame-header overhead causes `-4.63%` on 76.8 B packets) versus raw block `CompressBlock` (Level 9) for `LZ4HC` (`23.56%`). Fair comparisons should use block APIs for both.
- **Package naming & citation index**: `model/compresses/miniz/miniz.go` wraps Go's standard `compress/zlib` (correctly labeled `Zlib` in Table 1). In §2, `Zlib¹⁷` erroneously points to Ref. [17] (Miniz) instead of Ref. [20] (Go `compress/zlib`).

---

## 4. Dictionary Generalization Check (Clarification)

In the original benchmark, the DSC key dictionary was built from key frequencies over the dataset. Follow-up validation ([`results/holdout_and_synthetic.md`](results/holdout_and_synthetic.md)) confirms that:
- Strict 80/20 holdout (key map trained on 277,001 rows, tested on 69,251 unseen rows) gives the identical **64.05%** for CF-DSC.
- A freshly generated 346,252-row synthetic dataset with the same schema and resampled values yields **64.36%** for CF-DSC.

Fixed-schema key-name maps generalize without degradation to unseen payloads.
