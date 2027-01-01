#!/usr/bin/env python3
"""Generate a synthetic JSONL dataset with the same schema as the input.

Values are resampled from the observed per-key ranges / string pools; object
keys, types, nesting and arrays are preserved. Useful to test dictionary
generalisation (train on real data, evaluate on unseen messages).

Usage:
    python scripts/generator.py --input data/sample_1k.jsonl --rows 10000 --out data/synth_10k.jsonl
"""
import argparse, gzip, json, random
from collections import defaultdict


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--input", default="data/sample_1k.jsonl")
    ap.add_argument("--rows", type=int, default=10000)
    ap.add_argument("--out", default="data/synth.jsonl")
    ap.add_argument("--seed", type=int, default=20270101)
    ap.add_argument("--keep-key", default="type", help="keys copied verbatim (message type id)")
    ap.add_argument("--spread", type=float, default=0.0, help="widen numeric ranges by this fraction on each side (0 = observed range)")
    a = ap.parse_args()
    random.seed(a.seed)

    iopen = gzip.open if a.input.endswith(".gz") else open
    with iopen(a.input, "rt", encoding="utf-8") as fh:
        rows = [l.strip() for l in fh if l.strip()]
    num = defaultdict(list)
    strs = defaultdict(set)
    for l in rows:
        o = json.loads(l)
        for k, v in o.items():
            if isinstance(v, bool):
                continue
            if isinstance(v, (int, float)):
                num[k].append(v)
            elif isinstance(v, str):
                strs[k].add(v)
            elif isinstance(v, list):
                for el in v:
                    if isinstance(el, (int, float)) and not isinstance(el, bool):
                        num[k + ".el"].append(el)
    rng = {k: (min(v), max(v)) for k, v in num.items()}

    def mut(v, k):
        if isinstance(v, bool):
            return v
        if isinstance(v, int):
            lo, hi = rng.get(k, (0, 10))
            if lo == hi:
                lo, hi = lo - 1, hi + 1
            span = hi - lo
            lo2, hi2 = lo - a.spread * span, hi + a.spread * span
            return int(round(random.uniform(lo2, hi2)))
        if isinstance(v, float):
            lo, hi = rng.get(k, (0, 100))
            if lo == hi:
                lo, hi = lo * 0.8, hi * 1.2 + 1
            span = hi - lo
            lo2, hi2 = lo - a.spread * span, hi + a.spread * span
            return round(random.uniform(lo2, hi2), 2)
        if isinstance(v, str):
            # Identifier-like strings: keep length, allocation prefix and the
            # exact character-class composition (digit/letter counts), while
            # permuting the tail so each synthetic message gets a distinct ID.
            if len(v) >= 6 and all(c in "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ" for c in v) \
                    and (v.isdigit() or k in ("iccid", "imei", "imsi") or len(v) >= 12):
                keep = 8 if len(v) >= 12 else 0
                tail = list(v[keep:])
                random.shuffle(tail)
                return v[:keep] + "".join(tail)
            pool = list(strs.get(k) or [v])
            return random.choice(pool)
        if isinstance(v, list):
            return [mut(x, k + ".el") for x in v]
        if isinstance(v, dict):
            return {kk: mut(vv, kk) for kk, vv in v.items()}
        return v

    opener = gzip.open if a.out.endswith(".gz") else open
    with opener(a.out, "wt", encoding="utf-8") as f:
        for i in range(a.rows):
            o = json.loads(rows[i % len(rows)])
            no = {k: (v if k == a.keep_key else mut(v, k)) for k, v in o.items()}
            f.write(json.dumps(no, ensure_ascii=False) + "\n")
    print(f"wrote {a.rows} rows to {a.out}")


if __name__ == "__main__":
    main()
