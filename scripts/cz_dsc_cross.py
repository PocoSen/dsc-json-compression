#!/usr/bin/env python3
"""Fair cross-domain comparison for CZ-DSC.

Fixes the confound in cz_dsc_experiment.py's cross-domain check: each domain now
trains its OWN DSC key-substitution table on rows [20000:40000], and all methods
are evaluated on rows [0:20000] of that domain. Then compares:
  - CF-DSC (own key table)
  - CZ-DSC (own key table + paper-domain dsc_cbor Zstd dict)  -> dict generalisation
  - CZ-DSC (own key table + own-domain dsc_cbor Zstd dict)    -> same-domain optimum
  - JSON + Zstd (own-domain json Zstd dict)                   -> reference
"""
import gzip
import json
import os
import struct
import subprocess
import sys
import time

import zstandard as zstd

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cz_dsc_experiment import ROOT, HARNESS, CZSAMPLES, DICT_DIR, SPLIT_DIR, load_samples, parse_harness, run

CROSS = [
    ("smart_meter_50m", "data/benchmark/smart_meter_50m.jsonl.gz"),
    ("github_smartlight_raw", "data/benchmark/github_smartlight_raw.jsonl.gz"),
    ("ett_h1_50m", "data/benchmark/ett_h1_50m.jsonl.gz"),
    ("github_ev_raw", "data/benchmark/github_ev_raw.jsonl.gz"),
    ("smoke_real_raw", "data/benchmark/smoke_real_raw.jsonl.gz"),
]
CROSS_DIR = os.path.join(SPLIT_DIR, "cross")


def make_slices(label, rel):
    src = os.path.join(ROOT, rel)
    test_p = os.path.join(CROSS_DIR, label + "_test.jsonl.gz")
    train_p = os.path.join(CROSS_DIR, label + "_train.jsonl.gz")
    if os.path.exists(test_p) and os.path.exists(train_p):
        return train_p, test_p
    os.makedirs(CROSS_DIR, exist_ok=True)
    with gzip.open(src, "rt", encoding="utf-8") as fin:
        n = sum(1 for _ in fin)
    ntest = min(20000, n // 2)
    ntrain = min(20000, n - ntest)
    with gzip.open(src, "rt", encoding="utf-8") as fin, \
         gzip.open(test_p, "wt", encoding="utf-8", compresslevel=1) as fte, \
         gzip.open(train_p, "wt", encoding="utf-8", compresslevel=1) as ftr:
        for i, line in enumerate(fin):
            if i < ntest:
                fte.write(line)
            elif i < ntest + ntrain:
                ftr.write(line)
            else:
                break
    print(f"SLICE\t{label}\ttotal={n}\ttest={ntest}\ttrain={ntrain}", flush=True)
    return train_p, test_p


def train_own_dict(mode, train_p, label):
    raw = os.path.join(CROSS_DIR, f"{label}_{mode}.bin")
    dst = os.path.join(CROSS_DIR, f"{label}_{mode}.dict")
    if os.path.exists(dst):
        return dst
    run([CZSAMPLES, "-ds", train_p, "-mode", mode, "-out", raw, "-limit", "20000"])
    samples = load_samples(raw)
    d = zstd.train_dictionary(8192, samples, level=3).as_bytes()
    with open(dst, "wb") as f:
        f.write(d)
    os.remove(raw)
    return dst


def bench(test_p, train_p, method, zdict=None):
    cmd = [HARNESS, "-ds", test_p, "-method", method, "-trainds", train_p]
    if zdict:
        cmd += ["-zdict" if method.startswith("cz_dsc") else "-dict", zdict]
    return parse_harness(run(cmd))


def main():
    rows = []
    paper_dcd = os.path.join(DICT_DIR, "dict_dsc_cbor.dict")
    for label, rel in CROSS:
        train_p, test_p = make_slices(label, rel)
        own_dcd = train_own_dict("dsc_cbor", train_p, label)
        own_json = train_own_dict("json", train_p, label)
        cases = [
            ("cf_dsc", "CF-DSC (own key dict)", "cf_dsc", None),
            ("cz_dsc_nodict", "CZ-DSC (own key dict, no Zstd dict)", "cz_dsc_nodict", None),
            ("cz_dsc_paper_dict", "CZ-DSC (own key dict + paper Zstd dict)", "cz_dsc", paper_dcd),
            ("cz_dsc_own_dict", "CZ-DSC (own key dict + own Zstd dict)", "cz_dsc", own_dcd),
            ("zstd_fixed_own_dict", "JSON + Zstd (own Zstd dict)", "zstd_fixed", own_json),
        ]
        for key, desc, method, zdict in cases:
            d = bench(test_p, train_p, method, zdict)
            r = d["RESULT"]
            row = {"dataset": label, "key": key, "desc": desc, "method": method,
                   "verified": r["verified"], "SpaSaving": r["SpaSaving"],
                   "Ratio": r["Ratio"], "Time": r["Time"]}
            rows.append(row)
            print(f"CROSS_FAIR\t{label:24s}\t{key:20s}\t{r['SpaSaving']:>8s}\t"
                  f"Ratio={r['Ratio']:>5s}\tverified={r['verified']}", flush=True)
    out = os.path.join(ROOT, "results", "cz_dsc_experiment.json")
    d = json.load(open(out, encoding="utf-8"))
    d["cross_fair"] = rows
    with open(out, "w", encoding="utf-8") as f:
        json.dump(d, f, ensure_ascii=False, indent=2)
    print("DONE", len(rows), flush=True)


if __name__ == "__main__":
    main()
