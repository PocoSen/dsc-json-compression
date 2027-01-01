# DSC — Dynamic Dictionary JSON Compression Framework & Cloud-Edge Middleware for IoT

[中文文档](README.md) · [Live Demo](https://pocosen.github.io/dsc-json-compression/) · [How It Works](#2-how-dsc-works-a-byte-level-walkthrough-of-d--s--c) · [Cloud-Edge Protocol](#3-cloud-edge-dynamic-dictionary-protocol) · [Quick Start](#5-quick-start) · [Benchmarks](#6-benchmarks--selection-guide) · [Data Sources](DATA_SOURCES.md) · [Errata](ERRATA.md)

[![Go](https://img.shields.io/badge/Go-%3E%3D1.22-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/Code-MIT-green.svg)](LICENSE)
[![Data: CC BY 4.0](https://img.shields.io/badge/Data-CC%20BY%204.0-lightgrey.svg)](DATA_SOURCES.md)
[![DOI](https://img.shields.io/badge/Paper-10.1049%2Ficp.2025.2750-blue.svg)](https://doi.org/10.1049/icp.2025.2750)

**DSC** (**D**ictionary Substitution + **S**erialization + **C**ompression) is an open-source lossless JSON compression framework and cloud-edge dictionary coordination middleware built for bandwidth-metered, resource-constrained IoT deployments (such as 4G Cat.1 / DTU telemetry with short, schema-stable JSON payloads).

The repository delivers two complete, MIT-licensed components:
- **Pluggable Go Compression Framework & 11 Built-in Instances** (`model/`, `instance/`, `dictionary/`): decouples JSON compression into three swappable stages — key dictionary substitution, binary serialization (CBOR / MessagePack), and lightweight lossless compression (FastLZ / Snappy / LZ4 / LZ4HC / zlib / Zstd).
- **Cloud-Edge Dynamic Dictionary Middleware** (`decoder-go/`, `encoder-lua/`): enables **zero-training cold start** from a reserved empty dictionary (slot 0), **mixed integer/string CBOR keys** so newly added fields never drop, **online key-frequency tracking with FLWS scoring**, and an **8-slot version ring** with targeted MQTT self-healing pushes for zero-downtime rolling upgrades.

> This repository is an actively evolved open-source continuation of *DSC: A Compression Algorithm for JSON Communication Data in IoT* (Sen Wang, Kongwei Zhu, EIBDCT 2025, IET Conference Proceedings, DOI: [10.1049/icp.2025.2750](https://doi.org/10.1049/icp.2025.2750)). Post-publication additions include CZ-DSC, cross-industry benchmarks, and engineering refinements; paper corrections and implementation fixes are documented in [`ERRATA.md`](ERRATA.md).

---

## 1. Why DSC?

In industrial telemetry, smart agriculture, and municipal sensing, cellular edge devices (e.g., 4G Cat.1 DTUs) periodically report tiny JSON objects over metered links. In the paper's real-world poultry-house telemetry dataset (346,252 messages), compact JSON payloads average just **76.80 bytes** (min **41 B**, max **165 B**).

Existing approaches hit distinct trade-offs on tiny, repetitive JSON streams:

| Approach | Strength | Limitation on Short IoT JSON |
|---|---|---|
| **Raw lossless codecs** (FastLZ / Snappy / LZ4) | Zero dictionary ops | Little intra-packet repetition; ignores cross-message key redundancy. Saves only **21–24%** on 76.8 B packets (framed LZ4 even expands by **-4.63%**) |
| **Byte-level statistical dictionaries** (e.g., Zstd + 8 KB dict) | High peak ratio when well-trained | Requires offline sample collection, ~8 KB byte-level training, and **strict byte-for-byte sync** on both ends; schema/value drift demands retraining and redistribution |
| **Hard-coded static key tables** | Eliminates known key strings | Rigid once flashed to firmware; newly introduced sensors or fields bypass mapping until firmware updates |

**DSC shifts dictionary granularity from an 8 KB byte-level statistical model to a tiny schema-level key-to-integer map** (hundreds of bytes) and builds dictionary lifecycle management directly into the transport protocol:
- **Zero-training cold start**: devices transmit immediately using an empty slot-0 dictionary without any offline training corpus.
- **Lossless schema evolution**: mapped keys encode as compact integers while unmapped new keys travel as plain strings inside the same CBOR map.
- **Online growth & self-healing delivery**: the cloud counts key frequencies during decoding and pushes updated key maps via MQTT only to devices emitting unmapped keys or mismatched versions.
- **Backward-compatible rolling upgrades**: a 3-bit version ring keeps historical dictionaries alive in memory so older devices and in-flight frames decode seamlessly.

---

## 2. How DSC Works: A Byte-Level Walkthrough of D → S → C

DSC splits lossless JSON compression into three composable stages:

$$\text{JSON Text} \xrightarrow{\text{Jloads}} \text{JSON Object} \xrightarrow{\textbf{D}\text{ Key Substitution}} \text{Int-Keyed Map} \xrightarrow{\textbf{S}\text{ Serialization}} \text{Compact Binary} \xrightarrow{\textbf{C}\text{ Compression}} \text{Payload}$$

Decompression executes the exact inverse pipeline $\text{C}^{-1} \rightarrow \text{S}^{-1} \rightarrow \text{D}^{-1} \rightarrow \text{Jdumps}$ to restore semantically identical JSON.

### 2.1 Stage-by-Stage Byte Reduction on Real Telemetry

Consider two actual messages from the bundled desensitized dataset processed through the flagship **CF-DSC** (CBOR + FastLZ) pipeline:

**Sample A (Temperature telemetry, 164 B compact JSON)**:
```json
{"age":2,"lineTemp_1":0,"lineTemp_2":0,"lineTemp_3":0,"lineTemp_4":0,"targetTemp":220,"temp_1":220,"temp_2":220,"temp_3":220,"temp_4":0,"temp_average":220,"type":2}
```

1. **D — Dictionary Substitution**: Replaces known string keys with small integer IDs (e.g., `"type"→0`, `"lineTemp_3"→10`, `"lineTemp_1"→11`, `"temp_average"→18`, `"targetTemp"→19`). Keys absent from the dictionary remain untouched as strings, recursively across nested objects and arrays ([`model/substitutiones/cbor_substitution/encode.go`](model/substitutiones/cbor_substitution/encode.go)).
2. **S — Canonical CBOR Serialization**: Encodes the substituted map into RFC 8949 Canonical CBOR, eliminating JSON quotes, colons, commas, and braces. Crucially, **integer IDs `0–23` encode in just 1 byte in CBOR**, whereas a key like `"waterCurtainStartTemp"` consumes 23 bytes in JSON. CBOR maps natively allow `uint64` integer keys and `ByteString` string keys to coexist in the same object.
3. **C — Lightweight Compression**: Applies FastLZ (or Snappy / LZ4HC / Zstd) over the CBOR byte stream to compress remaining structural and value-level redundancy.

Measured byte sizes across both samples and the full 346,252-message dataset:

| Stage / Method | Sample A: Temp (164 B) | Sample B: Fan (80 B) | Full 346k Avg (76.80 B) | Full Space Saving |
|---|---:|---:|---:|---:|
| Compact JSON (baseline) | 164 B | 80 B | 76.80 B | 0.00% |
| Raw FastLZ on JSON | 97 B (-40.9%) | 55 B (-31.2%) | 60.08 B | 21.77% |
| **CF-DSC cold start (slot-0 empty dict)**: CBOR + FastLZ | 92 B (-43.9%) | 50 B (-37.5%) | 55.54 B | **27.68%** |
| **CF-DSC full dict (D + S only)**: Key Sub + CBOR | 54 B (-67.1%) | 33 B (-58.8%) | 26.94 B | **64.92%** |
| **CF-DSC full dict (D + S + C)**: Key Sub + CBOR + FastLZ | **53 B (-67.7%)** | **34 B (-57.5%)** | **27.61 B** | **64.05%** |

> Even on day one with an **empty slot-0 dictionary** (27.68% saving), CF-DSC outperforms compressing raw JSON with FastLZ (21.77%) or Snappy (23.13%). Once the 33-key map populates, average packet size drops from **76.80 B to 27.61 B** (64.05% saving, Ratio **2.78**).

### 2.2 Dictionary Construction: FLWS Scoring & Genetic Weight Optimization

CBOR integer encoding scales in discrete tiers:

| Assigned Integer ID | CBOR Wire Size | Allocation Priority |
|---|---|---|
| `0 – 23` | **1 byte** | Top 24 highest-value keys |
| `24 – 255` | **2 bytes** | Secondary keys |
| `256 – 65535` | **3 bytes** | Rare / tail keys |

Assigning IDs purely by frequency ignores key string length (saving a 2-byte key vs. a 21-byte key has very different byte payoff). [`dictionary/flws/`](dictionary/flws/) implements **FLWS (Frequency-Length Weighted Score)**:

1. **Box-Cox Power Transform** ([`boxcox.go`](dictionary/flws/boxcox.go)): Telemetry streams have heavily skewed key frequencies (e.g., 30 registration packets vs. 200,000 sensor packets). FLWS maximizes the log-likelihood $\mathcal{L}(\lambda)$ via Nelder-Mead optimization to find the optimal $\lambda$ and compress extreme frequency skew.
2. **Z-Score Normalization** ([`zscore.go`](dictionary/flws/zscore.go)): Standardizes both the transformed frequency vector $T$ and key length vector $L$ into zero-mean, unit-variance scores $X$ and $Y$.
3. **Weighted Ranking** ([`flws.go`](dictionary/flws/flws.go)): Computes the composite score with tunable weight $w \in [0, 1]$:
   $$Z_i = w \cdot X_i + (1 - w) \cdot Y_i$$
   and stably ranks keys in descending order to assign IDs `0, 1, 2, ...`.
4. **Offline Genetic Optimization** ([`dictionary/optimizer.go`](dictionary/optimizer.go)): `TrainWithFile` wraps `eaopt` to search for the optimal $w^*$ maximizing end-to-end compression ratio on a target corpus (also checking $w = 1.0$).

---

## 3. Cloud-Edge Dynamic Dictionary Protocol

Beyond the core library, the repository includes a closed-loop cloud-edge middleware (`encoder-lua/` + `decoder-go/`) that automates dictionary bootstrap, growth, and versioned synchronization.

![DSC Cloud-Edge Dynamic Dictionary Architecture](docs/figures/architecture-en.svg)

### 3.1 Four-Stage Dynamic Lifecycle

1. **Slot-0 Empty Bootstrap**:
   Cloud `TableGroup` ([`decoder-go/dsc/dictionary/core/dictable.go`](decoder-go/dsc/dictionary/core/dictable.go)) reserves slot `0` as a permanent empty table (`checkSum = ""`). Edge `TransportDSC` initializes with `self.dict = {}`, `dict_version = 0`, `dict_checksum = ""`. Devices begin compressing immediately with zero pre-provisioning.
2. **Partial Substitution & Coexisting Keys**:
   The edge encoder maps `newkey = dict[key] or key`. After decompressing and decoding CBOR, the cloud's [`SeparateKey`](decoder-go/dsc/utils/separateKeyForMap.go) splits keys into `intKeys []int64` and `stringKeys []string`. Mapped integer keys resolve through the versioned dictionary; new string keys pass through intact without data loss.
3. **Live Frequency Tracking & Targeted Self-Healing Push**:
   During every decode, [`GetDictionary`](decoder-go/dsc/dictionary/dictManager.go) updates global key counts (`CountTable.BatchUpdate`) and appends any newly observed `stringKeys` to the active dictionary (`dictGroup.Push`). When [`dsc.Parse`](decoder-go/dsc/service.go) sees unmapped keys (`len(UnCodeKeys) > 0`), an unrecognized version, or a decompression failure, it pushes `{version, checksum, dict}` over MQTT topic `/dsc/d/<clientId>` **only to that device**. On receipt, the edge checks `version`/`checksum` to decide between a full reset or an incremental merge.
4. **8-Slot Version Ring for Rolling Upgrades**:
   Calling `PUT /dict/update/:w` invokes FLWS on the live `CountTable`, writes the new dictionary into the next ring slot (`1–7`, skipping reserved slot `0`), and stamps a Unix hex `checkSum`. Because historical slots remain cached, `frame.Parse` looks up the exact table matching each incoming frame's header version — keeping legacy devices and in-flight frames decodable throughout rollouts.

### 3.2 Binary Frame Format (Wire Protocol)

Implemented identically in [`encoder-lua/frame.dsc.lua`](encoder-lua/frame.dsc.lua) and [`decoder-go/dsc/frame/frame.go`](decoder-go/dsc/frame/frame.go) (minimum header overhead: **1 byte**):

```text
 0   1   2   3   4   5   6   7
+---+---+---+---+---+---+---+---+
|  Ver (3b) |   LenCode (5b)    |  Byte 0: 3-bit version (0–7) + 5-bit length code
+---+---+---+---+---+---+---+---+
|   Extended Length (0/1/2/4B)  |  Present only if LenCode ∈ {24, 25, 26} (big-endian)
+-------------------------------+
|                               |
|   XOR-Obfuscated Payload      |  Compressed bytes ⊕ repeating SHA-256(checkSum)
|                               |
+-------------------------------+
```

- **Version (top 3 bits)**: `0–7`, indexing `TableGroup[version]` (`0` = reserved empty cold-start slot).
- **Variable Length (bottom 5 bits, CBOR-style)**:
  - `0–23`: payload length encoded directly in Byte 0 (**1-byte total header**);
  - `24`: 1-byte `uint8` length follows (≤ 255 B);
  - `25`: 2-byte big-endian `uint16` length follows (≤ 65,535 B);
  - `26`: 4-byte big-endian `uint32` length follows (≤ 4 GiB).
- **Checksum-Bound XOR**: The compressed payload is XOR-masked with the repeating 32-byte `SHA-256(checkSum)` digest of the frame's dictionary version. Beyond lightweight obfuscation, any checksum mismatch causes immediate decompression failure and triggers automatic dictionary resynchronization.

### 3.3 Cloud REST API & MQTT Topics

The Gin-based cloud middleware (`decoder-go/`, default port configured via `system.addr` in `config.yaml`, e.g., `11175`) exposes:

| Endpoint / Topic | Direction | Purpose |
|---|---|---|
| `POST /emqx/report` | EMQX Webhook → Cloud | Receives compressed uplink frames, decodes to JSON, and forwards via HTTP or MQTT republish |
| `GET /dict/key` | Ops → Cloud | Inspects active dictionary version, `checksum`, and key map |
| `GET /dict/count` | Ops → Cloud | Inspects live `CountTable` key frequencies |
| `PUT /dict/update/:w` | Ops → Cloud | Rebuilds dictionary via FLWS at weight `w ∈ [0, 1]` and rotates to the next ring slot |
| `/dsc/p/<device_id>` | Edge → Broker | Recommended uplink topic (when `dmc.mqttRepublish: true`, cloud strips `/dsc/p/` before republishing plain JSON) |
| `/dsc/d/<client_id>` | Cloud → Edge | Per-device dictionary push topic, auto-subscribed by `TransportDSC:auth(client_id)` |

---

## 4. Architecture & Developer Integration

### 4.1 Pluggable Core & 11 Built-in Instances

[`model/dsc_model.go`](model/dsc_model.go) composes three interfaces — `DictSubstitutionMethod`, `SerializationMethod`, and `CompressionMethod`. Swap any stage via `model.NewDSCMethod(D, S, C)` to create a new codec. All **11 built-in instances** under `instance/` include unit tests:

| Instance | Pipeline (D + S + C) | Directory | Role |
|---|---|---|---|
| **CF-DSC** ⭐ | Key Sub + CBOR + FastLZ | `instance/cbor_fastlz_dsc` | **Flagship default**: zero statistical dictionary ops, strong short-packet savings |
| **CS-DSC** | Key Sub + CBOR + Snappy | `instance/cbor_snappy_dsc` | Low-latency variant with near-CF ratios |
| **CZ-DSC** | Key Sub + CBOR + Zstd | `instance/cbor_zstd_dsc` | Exploratory instance: higher ratio ceiling on long payloads with per-domain Zstd dicts |
| **CLH-DSC** | Key Sub + CBOR + LZ4HC | `instance/cbor_lz4hc_dsc` | High-ratio LZ4HC backend |
| **CM-DSC / CL-DSC** | Key Sub + CBOR + zlib / LZ4 | `instance/cbor_miniz_dsc`, `cbor_lz4_dsc` | Paper reference variants |
| **MF / MS / MLH / MM / ML-DSC** | Key Sub + MessagePack + Codec | `instance/msgpack_*_dsc` | Demonstrates swappable MessagePack serialization |

### 4.2 Go Library Usage

```go
package main

import (
    "fmt"
    "dscModel/dictionary"
    cfdsc "dscModel/instance/cbor_fastlz_dsc"
    czdsc "dscModel/instance/cbor_zstd_dsc"
)

func main() {
    msg := `{"type":2,"age":2,"targetTemp":220,"temp_1":220,"temp_2":220,"temp_average":220}`

    // Build a key dictionary (in production, learned online by decoder-go)
    dict, _ := dictionary.GetDictionaryWithFile("data/sample_1k.jsonl", 1.0)

    // Flagship CF-DSC (pass empty map[string]int{} to test slot-0 cold start)
    compressed, err := cfdsc.Compress(msg, dict)
    if err != nil {
        panic(err)
    }
    restored, err := cfdsc.Decompress(compressed, dict)
    if err != nil {
        panic(err)
    }
    fmt.Printf("CF-DSC: %d B -> %d B, restored=%s\n", len(msg), len(compressed), restored)

    // Exploratory CZ-DSC (pass nil for no Zstd dict, or []byte for a trained DSC+CBOR dict)
    codec, _ := czdsc.New(dict, nil)
    defer codec.Close()
    zCompressed, _ := codec.Compress(msg)
    zRestored, _ := codec.Decompress(zCompressed)
    fmt.Printf("CZ-DSC: %d B -> %d B, restored=%s\n", len(msg), len(zCompressed), zRestored)
}
```

### 4.3 Edge Integration on LuatOS (`encoder-lua/`)

`TransportDSC` wraps the native LuatOS MQTT client so application code publishes plain JSON while compression, framing, and `/dsc/d/<client_id>` dictionary updates happen transparently (see [`encoder-lua/main.lua`](encoder-lua/main.lua)):

```lua
local transportDSC = require("transport.dsc")

local client = transportDSC.create(nil, "your-broker-host", 1883)
client:auth("D_" .. mcu.unique_id():toHex())  -- auto-subscribes /dsc/d/<client_id>
client:connect()

-- Publish plain JSON: Key Sub -> CBOR -> FastLZ -> DSC frame automatically applied
client:publish("/dsc/p/device01", '{"type":6,"fan_1":1,"fan_2":0}')
```

> `encoder-lua/` targets LuatOS firmware globals (`json`, `fastlz`, `crypto`, `log`, `mqtt`, `sys`). For desktop verification, use the Go library and benchmark harness.

---

## 5. Quick Start

### Prerequisites

- **Go >= 1.22** (`decoder-go/go.mod` specifies `go 1.23.3`; Go 1.23+ recommended)
- **Python >= 3.10** + `pip install zstandard` (only required for generating 50–500 MB synthetic datasets or running batch matrix scripts; pure Go builds, unit tests, and bundled-dataset reproduction need no Python)

### 1. Run Unit Tests

```bash
# Root framework: all 11 instances, FLWS, serialization, and codecs
go test ./...

# Cloud middleware module (no external broker required for unit tests)
cd decoder-go
cp config.example.yaml config.yaml      # Windows: copy config.example.yaml config.yaml
go build ./...
go test ./...
cd ..
```

### 2. Build Harness & Reproduce Bundled Paper Dataset

The full 346,252-row desensitized paper dataset (`data/paper_dataset_346k_desensitized.jsonl.gz`, only **134 KB** gzipped) and a 1,000-row smoke sample (`data/sample_1k.jsonl`) are bundled directly in the repo:

```bash
go build -o harness/harness ./harness   # Windows: -o harness/harness.exe

# 1,000-row smoke test
./harness/harness -ds data/sample_1k.jsonl -method cf_dsc

# Full 346,252-row paper dataset reproduction
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method cf_dsc
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method zstd_fixed -dict data/dictionary_max.dict
```

Sample output (wall time depends on CPU; `SpaSaving` and `Ratio` are deterministic):

```text
DATASET rows=346252 totalBytes=26591109 totalMiB=25.36 avg=76.80 min=41 max=165
DICT_SOURCE train=<same as ds>
DICT    entries=33
RESULT  cf_dsc  n=346252 SpaSaving=64.05% Time=5.29s Ratio=2.78 AvgTPS=4.79MB/s TRR=1.72 verified=true
```

Key harness flags: `-ds` (input `.jsonl`/`.jsonl.gz`), `-trainds` (separate dictionary training file), `-method` (21 methods covering all 11 DSC instances plus `lz4`, `lz4hc`, `snappy`, `fastlz`, `miniz`, `zstd_fixed`, `zstd_fixed_nodict`, `zstd_orig`, `none`), `-dict`/`-zdict` (Zstd dictionary path), `-limit` (first N rows), `-raw` (compress raw lines without JSON re-marshaling).

### 3. Generate Large Multi-Industry Benchmarks & Run CZ-DSC Experiments

```bash
pip install zstandard

# Generate 50 MB paper-domain and industry datasets (smart_meter, vehicle, env, plc, wearable, smart_home)
python scripts/gen_datasets.py --profile paper --target-mb 50 \
    --base data/paper_dataset_346k_desensitized.jsonl.gz \
    --out data/benchmark/paper_50m.jsonl.gz
python scripts/gen_datasets.py --profile smart_meter --target-mb 50 \
    --out data/benchmark/smart_meter_50m.jsonl.gz

# Scale bundled MIT real-world snapshots offline to 50 MB
python scripts/import_github_datasets.py --target-mb 50

# Train per-domain 8 KB Zstd dicts and run full 7-method matrix
python scripts/run_benchmarks.py --workers 6

# Run strict 80/20 CZ-DSC holdout & cross-domain experiments
go build -o tools/czsamples/czsamples ./tools/czsamples
python scripts/cz_dsc_experiment.py
python scripts/cz_dsc_cross.py
```

### 4. Run the Cloud Middleware

```bash
cd decoder-go
cp config.example.yaml config.yaml   # edit mqtt.host / port and system.addr
go run .
```

The middleware loads `./config.yaml` by default (or `DSC_CONFIG=/path/to/config.yaml`). Configure an EMQX webhook forwarding uplink topics (recommended `/dsc/p/<device_id>`) to `http://<host>:<addr>/emqx/report`; with `dmc.mqttRepublish: true`, decoded JSON is republished to the topic with `/dsc/p/` stripped.

---

## 6. Benchmarks & Selection Guide

> **Evaluation protocol**: Every dataset is JSON Lines (one JSON object per line). The harness canonicalizes each record to compact JSON, **compresses and decompresses every message independently**, and verifies semantic round-trip equality (`eqJSON`, `verified=true`) — never whole-file batch compression.

### 6.1 Full Desensitized Paper Dataset (346,252 messages, 25.36 MiB, avg 76.80 B)

| Compressor | Space Saving | Ratio | Ref. Time (s)* | Dictionary Sync Requirement |
|---|---:|---:|---:|---|
| **CF-DSC** (CBOR + FastLZ + Key Map) | **64.05%** | **2.78** | 5.05 | Tiny key map only (empty slot-0 boot OK) |
| CLH-DSC (CBOR + LZ4HC + Key Map) | 62.75% | 2.68 | 18.60 | Tiny key map only |
| CS-DSC (CBOR + Snappy + Key Map) | 62.31% | 2.65 | 4.74 | Tiny key map only |
| CM-DSC (CBOR + zlib + Key Map) | 49.99% | 2.00 | 37.74 | Tiny key map only |
| CL-DSC (CBOR + LZ4 + Key Map) | 40.18% | 1.67 | 118.20 | Tiny key map only |
| Zstd (paper's 7 KB dict, reused codec) | 33.36% | 1.50 | 3.78 | 8 KB byte-level dict, byte-identical sync |
| LZ4HC (raw block on JSON) | 23.56% | 1.31 | 12.78 | None |
| Snappy (on JSON) | 23.13% | 1.30 | 0.11 | None |
| FastLZ (on JSON) | 21.77% | 1.28 | 0.68 | None |
| zlib (package `miniz`, backed by `compress/zlib`) | 20.48% | 1.26 | 29.46 | None |
| LZ4 (framed writer on JSON) | -4.63% | 0.96 | 106.38 | None |

*\* Reference single-threaded round-trip (compress + decompress) timings; Zstd uses the corrected reusable `Codec` (see [`docs/zstd-fix.md`](docs/zstd-fix.md)). On strict 80/20 holdout (69,251 unseen rows) and fresh synthetic 346k data, CF-DSC scores **64.05%** and **64.36%**, confirming key-map generalization without decay ([`results/holdout_and_synthetic.md`](results/holdout_and_synthetic.md)).*

> **Note on Zstd dictionary quality**: The 33.36% baseline reproduces the paper's original 7,108 B dictionary (`data/dictionary_max.dict`). Training a fresh 8 KB JSON Zstd dictionary with `zstandard` on the same training split raises raw JSON + Zstd to **64.94%** on the holdout set and **66.18% (Ratio 2.96)** on the full dataset. The decisive trade-off between Zstd and CF-DSC is therefore **offline dictionary training and byte-identical fleet synchronization** rather than peak ratio alone.

### 6.2 Cross-Industry Matrix Summary (19 Datasets × 7 Methods)

Full 133-run results are published in [`results/benchmark_matrix.md`](results/benchmark_matrix.md) and [`results/benchmark_matrix.json`](results/benchmark_matrix.json). Representative datasets (Zstd uses a domain-matched 8 KB dictionary per dataset; paper-domain sets use `dictionary_max.dict`):

| Dataset | Domain | Rows | Avg B | CF-DSC | CS-DSC | Zstd (8 KB dict) | FastLZ |
|---|---|---:|---:|---:|---:|---:|---:|
| `paper_346k_desensitized` | Poultry-house 4G DTU (real) | 346,252 | 76.80 B | **64.05% / 2.78** | 62.31% / 2.65 | 33.36% / 1.50 | 21.77% / 1.28 |
| `paper_500m` | Paper domain 500 MB scale | 6,476,095 | 77.21 B | **64.23% / 2.80** | 62.51% / 2.67 | 30.15% / 1.43 | 19.78% / 1.25 |
| `github_smartlight_raw` | Smart streetlights (real, MIT) | 3,836 | 167.59 B | **66.82% / 3.01** | 66.23% / 2.96 | 55.06% / 2.23 | 7.45% / 1.08 |
| `ett_h1_50m` | Transformer temperature (ETDataset) | 208,063 | 239.15 B | **62.75% / 2.68** | 62.40% / 2.66 | 58.01% / 2.38 | 6.59% / 1.07 |
| `wearable_50m` | Health wearables (synthetic) | 306,715 | 162.57 B | **46.24% / 1.86** | 45.13% / 1.82 | 44.36% / 1.80 | 1.17% / 1.01 |
| `smoke_real_raw` | Smoke sensors (real, DataCastle) | 62,630 | 258.04 B | 51.76% / 2.07 | 51.11% / 2.05 | **55.03% / 2.22** | 6.00% / 1.06 |
| `smart_meter_50m` | Smart meters (synthetic) | 250,817 | 198.21 B | 35.81% / 1.56 | 35.10% / 1.54 | **49.41% / 1.98** | 3.27% / 1.03 |
| `github_ev_raw` | EV nested specs (real, MIT) | 293 | 601.96 B | 59.02% / 2.44 | 59.05% / 2.44 | **66.17% / 2.96** | 19.92% / 1.25 |

Across all 19 datasets against 8 KB-dict Zstd, CF-DSC achieves **10 wins and 9 losses** (+7.04 pp average). CF-DSC excels on short, key-heavy telemetry; on longer 200–600 B records dominated by repetitive string/numeric values, byte-level statistical dictionaries gain an edge.

### 6.3 CZ-DSC Holdout Study: Dictionary Training Domain Matters

On a strict **80/20 line split** of the paper dataset (**277,001 train / 69,251 unseen test**), both key maps and 8 KB Zstd dictionaries were trained solely on the training split ([`results/cz_dsc_experiment.json`](results/cz_dsc_experiment.json)):

| Method (69,251 unseen holdout rows) | Zstd Dict Training Input | SpaSaving | Ratio | Round-Trip (s) |
|---|---|---:|---:|---:|
| **CF-DSC** (CBOR + FastLZ) | None | **64.06%** | **2.78** | 1.08 |
| CZ-DSC (no Zstd dict) | None | 48.04% | 1.92 | 1.00 |
| CZ-DSC (mismatched JSON dict) | Compact JSON text | 42.84% | 1.75 | 1.34 |
| CZ-DSC (mismatched CBOR dict) | Plain CBOR bytes | 42.84% | 1.75 | 1.39 |
| CZ-DSC (matched DSC + CBOR dict) | **Post-DSC CBOR bytes** | **64.18%** | **2.79** | 1.29 |
| JSON + Zstd (fresh 8 KB JSON dict) | Compact JSON text | 64.94% | 2.85 | 0.42 |

Three key findings (including 5 cross-domain split evaluations in `scripts/cz_dsc_cross.py`):
1. **Train Zstd on what Zstd actually sees**: Feeding a JSON-trained or plain-CBOR-trained dictionary to CZ-DSC drops saving to **42.84% — worse than using no Zstd dictionary at all (48.04%)**.
2. **Without a Zstd statistical dictionary, CF-DSC wins 6/6**: CF-DSC beats dictionary-free CZ-DSC by **+16.02 pp** on the paper holdout and **+1.40 to +7.36 pp** across all 5 cross-domain datasets.
3. **With per-domain 8 KB Zstd dictionaries, CZ-DSC shines on longer payloads**: CZ-DSC overtakes CF-DSC by **+8.26 to +28.11 pp** on the 5 longer cross-domain datasets, while adding only **+0.12 pp** (64.18% vs. 64.06%) at higher latency on the 76.8 B paper telemetry.

### 6.4 Practical Selection Guide

| Codec | Best Fit | Key Trade-off |
|---|---|---|
| **CF-DSC** ⭐ | Short 4G Cat.1 / DTU telemetry, large heterogeneous fleets, evolving schemas, zero-ops cold start | Tiny schema-only key map, empty-slot bootstrap, version-ring tolerance |
| **CS-DSC** | Same as CF-DSC with tighter CPU/latency budgets | ~0.5–1.7 pp lower saving in exchange for Snappy speed |
| **CZ-DSC (with Zstd dict)** | Longer stationary payloads (>150 B) where per-domain 8 KB dict ops are acceptable | Highest combined ratio on structured multi-field records, requires strict byte-identical Zstd dict sync |
| **JSON + Zstd (with dict)** | High-throughput server/gateway links with stable schemas and managed dictionary distribution | Fastest throughput, skips JSON/CBOR parsing, still requires offline per-domain dict maintenance |

---

## 7. Repository Structure, Desensitization & Errata

### Directory Layout

```text
.
├── model/                 Core D / S / C interfaces and CBOR, MessagePack, FastLZ, Snappy, LZ4, zlib codecs
├── instance/              11 pluggable DSC instances (cbor_fastlz_dsc, cbor_snappy_dsc, cbor_zstd_dsc, ...)
├── dictionary/            Offline key counting, FLWS (Box-Cox + Z-Score) export, genetic optimizer (eaopt)
├── decoder-go/            Standalone cloud middleware module (Gin API, 8-slot TableGroup, frame parser, MQTT push)
├── encoder-lua/           Edge LuatOS Lua encoder (cf.dsc.lua, frame.dsc.lua, transport.dsc.lua, main.lua)
├── benchmark/             Metric computation & Zstd wrappers (including reusable Codec fix)
├── harness/               Per-record JSONL benchmark runner (21 methods, semantic eqJSON verification)
├── tools/czsamples/       Sample exporter for JSON, plain CBOR, and DSC+CBOR Zstd dictionary training
├── scripts/               Desensitization, synthetic/cross-industry generators, matrix & CZ-DSC runners
├── data/                  Bundled compact datasets (346k desensitized paper set, sample_1k, MIT snapshots, dicts)
├── results/               133-run benchmark matrix, CZ-DSC holdout JSON, reproduction & generalization logs
├── docs/                  Architecture SVGs, Zstd timing analysis (zstd-fix.md), interactive page (index.html)
├── DATA_SOURCES.md        Full provenance and licensing for all bundled and generated datasets
├── ERRATA.md              Published paper errata and implementation fixes
└── CITATION.cff / LICENSE / NOTICE
```

### Privacy & Desensitization

The sole device identifier (`iccid`) in the poultry-house dataset is pseudonymized via [`scripts/desensitize.py`](scripts/desensitize.py) using a seeded 6-round HMAC-SHA256 Feistel format-preserving bijection. It preserves the 8-char prefix, string length, character distribution, and exact repetition cardinality without collisions, leaving all compression metrics unchanged ([`data/desensitization_report.json`](data/desensitization_report.json)). No real device IDs, database dumps, EMQX backups, or credentials exist in this repository.

Third-party dataset attributions and redistribution rules (DataCastle SmokeDetection, GitHub `Gabs313` smart streetlights, `chargeprice/open-ev-data`, and non-redistributed CC BY-ND 4.0 `ETDataset`) are detailed in [`DATA_SOURCES.md`](DATA_SOURCES.md) and [`NOTICE`](NOTICE).

### Paper Errata

Published paper corrections — including the per-packet Zstd encoder/decoder reconstruction bug (fixing timing from 1175.18 s to ~3.78 s while keeping the 33.36% ratio unchanged), raw-file vs. canonicalized input statistics, and minor citation typos — are documented in [`ERRATA.md`](ERRATA.md) and [`docs/zstd-fix.md`](docs/zstd-fix.md). This repository defaults to the corrected reusable Zstd codec (`zstd_fixed`) while retaining `zstd_orig` for exact historical reproduction.

---

## 8. License & Citation

- **Code**: [MIT License](LICENSE) — permissive for commercial use, modification, and closed-source integration.
- **Desensitized & Synthetic Data**: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/); third-party datasets retain their original licenses (see [`DATA_SOURCES.md`](DATA_SOURCES.md)).

```bibtex
@inproceedings{wang2025dsc,
  title     = {DSC: A Compression Algorithm for JSON Communication Data in IoT},
  author    = {Wang, Sen and Zhu, Kongwei},
  booktitle = {2025 4th International Conference on Electronic Information Engineering, Big Data and Computer Technology (EIBDCT)},
  year      = {2025},
  publisher = {IET Conference Proceedings},
  doi       = {10.1049/icp.2025.2750}
}
```
