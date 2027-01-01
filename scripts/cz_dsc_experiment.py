#!/usr/bin/env python3
"""CZ-DSC (CBOR + Zstd) experiment with strict train/test separation.

训练/测试严格分离：
  1. 论文脱敏集按行切分为 train (80%) / test (20%)；
  2. Zstd 字典和 DSC key 替换字典都只在 train 上训练；
  3. 全部候选方法在完全未见过的 test 上评测。
  4. 额外做跨域泛化：用论文域字典直接测其他独立数据集。

对比三种 Zstd 字典训练输入：
  - json     : 紧凑 JSON 文本（zstd_fixed 的口径）
  - cbor     : 纯 CBOR 字节（无 DSC key 替换）
  - dsc_cbor : DSC key 替换 + CBOR 字节（CZ-DSC 压缩器实际看到的输入）
"""
import argparse
import gzip
import json
import os
import struct
import subprocess
import sys
import time

import zstandard as zstd

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
HARNESS = os.path.join(ROOT, "harness", "harness.exe" if os.name == "nt" and os.path.exists(os.path.join(ROOT, "harness", "harness.exe")) else "harness")
CZSAMPLES = os.path.join(ROOT, "tools", "czsamples", "czsamples")
PAPER_DS = os.path.join(ROOT, "data", "paper_dataset_346k_desensitized.jsonl.gz")
SPLIT_DIR = os.path.join(ROOT, "data", "splits")
DICT_DIR = os.path.join(ROOT, "data", "cz_dicts")
RES_DIR = os.path.join(ROOT, "results")


def run(cmd, **kw):
    p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, **kw)
    if p.returncode != 0:
        raise RuntimeError(f"cmd failed: {' '.join(cmd)}\n{p.stderr[:800]}")
    return p.stdout


def parse_harness(out):
    d = {}
    for line in out.splitlines():
        if line.startswith(("DATASET\t", "RESULT\t", "SPLIT\t")):
            parts = line.split("\t")
            d[parts[0]] = dict(kv.split("=", 1) for kv in parts[1:] if "=" in kv)
    return d


def make_split(train_ratio=0.8):
    os.makedirs(SPLIT_DIR, exist_ok=True)
    tr = os.path.join(SPLIT_DIR, "paper_train.jsonl.gz")
    te = os.path.join(SPLIT_DIR, "paper_test.jsonl.gz")
    if os.path.exists(tr) and os.path.exists(te):
        return tr, te
    n = 0
    with gzip.open(PAPER_DS, "rt", encoding="utf-8") as f:
        for _ in f:
            n += 1
    cut = int(n * train_ratio)
    nt = 0
    with gzip.open(PAPER_DS, "rt", encoding="utf-8") as fin, \
         gzip.open(tr, "wt", encoding="utf-8", compresslevel=1) as ftr, \
         gzip.open(te, "wt", encoding="utf-8", compresslevel=1) as fte:
        for i, line in enumerate(fin):
            if i < cut:
                ftr.write(line)
                nt += 1
            else:
                fte.write(line)
    print(f"SPLIT\ttotal={n}\ttrain={nt}\ttest={n - nt}\tratio={train_ratio}", flush=True)
    return tr, te


def load_samples(path):
    samples = []
    with open(path, "rb") as f:
        while True:
            hdr = f.read(4)
            if len(hdr) < 4:
                break
            ln = struct.unpack("<I", hdr)[0]
            samples.append(f.read(ln))
    return samples


def train_dicts(train_ds, dict_size=8192, limit=100000):
    os.makedirs(DICT_DIR, exist_ok=True)
    out = {}
    for mode in ("json", "cbor", "dsc_cbor"):
        raw = os.path.join(DICT_DIR, f"samples_{mode}.bin")
        dst = os.path.join(DICT_DIR, f"dict_{mode}.dict")
        run([CZSAMPLES, "-ds", train_ds, "-mode", mode, "-out", raw, "-limit", str(limit)])
        samples = load_samples(raw)
        d = zstd.train_dictionary(dict_size, samples, level=3).as_bytes()
        with open(dst, "wb") as f:
            f.write(d)
        out[mode] = dst
        print(f"ZDICT_TRAIN\tmode={mode}\tsamples={len(samples)}\tsize={len(d)}\tpath={dst}", flush=True)
        os.remove(raw)
    return out


def benchmark(ds_path, method, train_ds, zdict=None, limit=0):
    cmd = [HARNESS, "-ds", ds_path, "-method", method, "-trainds", train_ds]
    if zdict:
        flag = "-zdict" if method.startswith("cz_dsc") else "-dict"
        cmd += [flag, zdict]
    if limit > 0:
        cmd += ["-limit", str(limit)]
    d = parse_harness(run(cmd))
    return d


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--dict-size", type=int, default=8192)
    ap.add_argument("--train-ratio", type=float, default=0.8)
    ap.add_argument("--sample-limit", type=int, default=100000)
    args = ap.parse_args()

    train_ds, test_ds = make_split(args.train_ratio)
    dicts = train_dicts(train_ds, args.dict_size, args.sample_limit)

    cases = [
        ("cf_dsc", "CF-DSC (CBOR + FastLZ)", "cf_dsc", None),
        ("cz_dsc_nodict", "CZ-DSC (CBOR + Zstd, no dict)", "cz_dsc_nodict", None),
        ("cz_dsc_json", "CZ-DSC, dict trained on JSON", "cz_dsc", dicts["json"]),
        ("cz_dsc_cbor", "CZ-DSC, dict trained on CBOR", "cz_dsc", dicts["cbor"]),
        ("cz_dsc_dsc_cbor", "CZ-DSC, dict trained on DSC+CBOR", "cz_dsc", dicts["dsc_cbor"]),
        ("zstd_fixed_json", "JSON + Zstd (dict on JSON)", "zstd_fixed", dicts["json"]),
    ]

    rows = []
    for key, desc, method, zdict in cases:
        t0 = time.time()
        d = benchmark(test_ds, method, train_ds, zdict)
        r = d.get("RESULT", {})
        s = d.get("SPLIT", {})
        row = {
            "key": key, "desc": desc, "method": method,
            "zdict": os.path.basename(zdict) if zdict else "",
            "dataset": "paper_test", "rows": int(r.get("n", 0)),
            "SpaSaving": r.get("SpaSaving", ""), "Ratio": r.get("Ratio", ""),
            "Time": r.get("Time", ""), "AvgTPS": r.get("AvgTPS", ""),
            "TRR": r.get("TRR", ""), "verified": r.get("verified", ""),
            "compress": s.get("compress", ""), "decompress": s.get("decompress", ""),
            "avg_comp_us": s.get("avg_comp_us", ""), "avg_decomp_us": s.get("avg_decomp_us", ""),
        }
        rows.append(row)
        print(f"TEST\t{key:20s}\t{row['SpaSaving']:>8s}\tRatio={row['Ratio']:>5s}\t"
              f"Time={row['Time']:>6s}\tcomp={row['compress']:>6s}s\tdecomp={row['decompress']:>6s}s\t"
              f"verified={row['verified']}", flush=True)

    # 跨域泛化：论文域训练的字典/密钥表，直接测其他独立数据集（取前 20,000 条）
    cross = [
        ("smart_meter_50m", "data/benchmark/smart_meter_50m.jsonl.gz"),
        ("github_smartlight_raw", "data/benchmark/github_smartlight_raw.jsonl.gz"),
        ("ett_h1_50m", "data/benchmark/ett_h1_50m.jsonl.gz"),
        ("github_ev_raw", "data/benchmark/github_ev_raw.jsonl.gz"),
        ("smoke_real_raw", "data/benchmark/smoke_real_raw.jsonl.gz"),
    ]
    for label, path in cross:
        full = os.path.join(ROOT, path)
        if not os.path.exists(full):
            continue
        for key, desc, method, zdict in [
            ("cf_dsc", "CF-DSC (CBOR + FastLZ)", "cf_dsc", None),
            ("cz_dsc_dsc_cbor", "CZ-DSC, paper-domain dict", "cz_dsc", dicts["dsc_cbor"]),
            ("cz_dsc_nodict", "CZ-DSC, no dict", "cz_dsc_nodict", None),
        ]:
            d = benchmark(full, method, train_ds, zdict, limit=20000)
            r = d.get("RESULT", {})
            s = d.get("SPLIT", {})
            row = {
                "key": key, "desc": desc, "method": method,
                "zdict": os.path.basename(zdict) if zdict else "",
                "dataset": label, "rows": int(r.get("n", 0)),
                "SpaSaving": r.get("SpaSaving", ""), "Ratio": r.get("Ratio", ""),
                "Time": r.get("Time", ""), "AvgTPS": r.get("AvgTPS", ""),
                "TRR": r.get("TRR", ""), "verified": r.get("verified", ""),
                "compress": s.get("compress", ""), "decompress": s.get("decompress", ""),
                "avg_comp_us": s.get("avg_comp_us", ""), "avg_decomp_us": s.get("avg_decomp_us", ""),
            }
            rows.append(row)
            print(f"CROSS\t{label:24s}\t{key:18s}\t{row['SpaSaving']:>8s}\tverified={row['verified']}", flush=True)

    os.makedirs(RES_DIR, exist_ok=True)
    with open(os.path.join(RES_DIR, "cz_dsc_experiment.json"), "w", encoding="utf-8") as f:
        json.dump({"train_ds": "data/splits/paper_train.jsonl.gz",
                   "test_ds": "data/splits/paper_test.jsonl.gz",
                   "dicts": {k: os.path.relpath(v, ROOT) for k, v in dicts.items()},
                   "rows": rows}, f, ensure_ascii=False, indent=2)
    print(f"DONE\trows={len(rows)}", flush=True)


if __name__ == "__main__":
    main()
