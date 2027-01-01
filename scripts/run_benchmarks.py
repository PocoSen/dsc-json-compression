#!/usr/bin/env python3
"""Run the compression benchmark matrix across all datasets in data/benchmark/.

For each dataset, trains a domain-matched 8 KB zstd dictionary (except the paper
domain, which uses the paper's own data/dictionary_max.dict) and runs the core
compressors through the Go harness. Results are written to JSON, Markdown and a
raw log under results/.

Usage:
    python scripts/run_benchmarks.py --workers 6
"""
import argparse
import concurrent.futures
import gzip
import json
import os
import re
import subprocess
import sys
import time

import zstandard as zstd

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
HARNESS = os.path.join(ROOT, "harness", "harness.exe" if os.name == "nt" and os.path.exists(os.path.join(ROOT, "harness", "harness.exe")) else "harness")
PAPER_DICT = os.path.join(ROOT, "data", "dictionary_max.dict")
DICT_DIR = os.path.join(ROOT, "results", "dicts")
RESULTS_DIR = os.path.join(ROOT, "results")
METHODS = ["cf_dsc", "cs_dsc", "clh_dsc", "zstd_fixed", "snappy", "lz4hc", "fastlz"]


def list_datasets():
    out = [("paper_dataset_346k_desensitized.jsonl.gz",
            os.path.join(ROOT, "data", "paper_dataset_346k_desensitized.jsonl.gz"),
            "paper_346k_desensitized")]
    bdir = os.path.join(ROOT, "data", "benchmark")
    for fn in sorted(os.listdir(bdir)):
        if fn.endswith(".jsonl.gz"):
            label = fn.replace(".jsonl.gz", "")
            out.append((fn, os.path.join(bdir, fn), label))
    return out


def train_dict(path, name):
    """Train an 8 KB zstd dictionary from up to 20 MB sampled from the dataset."""
    os.makedirs(DICT_DIR, exist_ok=True)
    dst = os.path.join(DICT_DIR, name + ".dict")
    if os.path.exists(dst):
        return dst
    samples = []
    total = 0
    with gzip.open(path, "rt", encoding="utf-8") as f:
        for line in f:
            samples.append(line.strip().encode("utf-8"))
            total += len(line)
            if total >= 20_000_000 or len(samples) >= 200000:
                break
    dict_bytes = zstd.train_dictionary(8192, samples, level=3).as_bytes()
    with open(dst, "wb") as f:
        f.write(dict_bytes)
    return dst


def run_one(ds_path, label, method, dict_path):
    cmd = [HARNESS, "-ds", ds_path, "-method", method]
    if method == "zstd_fixed":
        cmd += ["-dict", dict_path]
    t0 = time.time()
    p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, timeout=3600)
    wall = time.time() - t0
    if p.returncode != 0:
        raise RuntimeError(f"{label}/{method} failed: {p.stderr[:500]}")
    data = {}
    for line in p.stdout.splitlines():
        if line.startswith("DATASET\t"):
            for kv in line.split("\t")[1:]:
                if "=" in kv:
                    k, v = kv.split("=", 1)
                    data[k] = v
        elif line.startswith("RESULT\t"):
            for kv in line.split("\t")[1:]:
                if "=" in kv:
                    k, v = kv.split("=", 1)
                    data[k] = v
    data["label"] = label
    data["method"] = method
    data["wall_s"] = round(wall, 2)
    return data


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--workers", type=int, default=6)
    ap.add_argument("--only", default="", help="comma-separated dataset labels to run")
    ap.add_argument("--append", action="store_true",
                    help="merge results with existing benchmark_matrix.json instead of replacing it")
    args = ap.parse_args()

    if not os.path.exists(HARNESS):
        subprocess.run(["go", "build", "-o", HARNESS, "./harness"], cwd=ROOT, check=True,
                       env={**os.environ, "GOFLAGS": "-mod=mod"})

    datasets = list_datasets()
    if args.only:
        wanted = set(args.only.split(","))
        datasets = [d for d in datasets if d[2] in wanted]

    # Train / resolve one zstd dictionary per dataset before parallel execution
    dicts = {}
    for fn, path, label in datasets:
        if fn.startswith("paper_") or fn.startswith("paper_dataset"):
            dicts[label] = PAPER_DICT
        else:
            dicts[label] = train_dict(path, label.replace(" ", "_"))
        print(f"DICT {label} -> {os.path.relpath(dicts[label], ROOT)} ({os.path.getsize(dicts[label])} B)", flush=True)

    jobs = [(path, label, m, dicts[label]) for fn, path, label in datasets for m in METHODS]
    results = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
        futs = {ex.submit(run_one, *j): j for j in jobs}
        for i, fut in enumerate(concurrent.futures.as_completed(futs), 1):
            j = futs[fut]
            try:
                r = fut.result()
                results.append(r)
                print(f"[{i}/{len(jobs)}] {r['label']:28s} {r['method']:11s} "
                      f"SpaSaving={r.get('SpaSaving','?'):>8s} Ratio={r.get('Ratio','?'):>5s} "
                      f"verified={r.get('verified')} wall={r['wall_s']}s", flush=True)
            except Exception as e:
                print(f"[{i}/{len(jobs)}] ERROR {j[1]}/{j[2]}: {e}", flush=True)

    if args.append:
        merged_path = os.path.join(RESULTS_DIR, "benchmark_matrix.json")
        if os.path.exists(merged_path):
            old = json.load(open(merged_path, encoding="utf-8"))
            new_keys = {(r["label"], r["method"]) for r in results}
            results = [r for r in old if (r["label"], r["method"]) not in new_keys] + results
    all_labels = [d[2] for d in list_datasets()]
    order = {l: i for i, l in enumerate(all_labels)}
    results.sort(key=lambda r: (order.get(r["label"], 999), METHODS.index(r["method"])))
    os.makedirs(RESULTS_DIR, exist_ok=True)
    with open(os.path.join(RESULTS_DIR, "benchmark_matrix.json"), "w", encoding="utf-8") as f:
        json.dump(results, f, ensure_ascii=False, indent=2)

    # Markdown table: one row per dataset, columns = methods (SpaSaving % / Ratio)
    lines = ["# Benchmark matrix (all datasets, core compressors)", "",
             "SpaSaving % / Ratio. `zstd_fixed` uses a domain-matched 8 KB zstd dictionary "
             "(`data/dictionary_max.dict` for paper-domain sets, `results/dicts/<dataset>.dict` otherwise).",
             "Every run is round-trip verified by the harness.", "",
             "| dataset | rows | avg B | " + " | ".join(METHODS) + " |",
             "|---|---:|---:|" + "|".join(["---:"] * len(METHODS)) + "|"]
    by_label = {}
    for r in results:
        by_label.setdefault(r["label"], {})[r["method"]] = r
    for label in [l for l in all_labels if l in by_label]:
        row = by_label[label]
        first = next(iter(row.values()), {})
        cells = []
        for m in METHODS:
            r = row.get(m)
            cells.append(f"{r['SpaSaving']} / {r['Ratio']}" if r else "—")
        lines.append(f"| `{label}` | {first.get('rows','—')} | {first.get('avg','—')} | " + " | ".join(cells) + " |")
    with open(os.path.join(RESULTS_DIR, "benchmark_matrix.md"), "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")
    print(f"WROTE {len(results)} rows -> results/benchmark_matrix.json / .md")


if __name__ == "__main__":
    main()
