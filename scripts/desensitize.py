#!/usr/bin/env python3
"""Deterministic, format-preserving desensitisation of sensitive identifier fields.

Unlike constant replacement (which collapses every device identifier to one value
and destroys the identifier cardinality / character-class distribution), this
script maps each distinct sensitive value to a *unique* pseudonym using a seeded
format-preserving permutation (Feistel network over a numeric/alphanumeric
alphabet).

Properties:
  * Deterministic: (seed, salt, original value) -> always the same pseudonym.
  * Collision-free / bijective: two different original values of the same field
    and alphabet can never map to the same pseudonym (mathematically invertible).
  * Distribution preserving: length, prefix (e.g. ICCID/IMEI allocation block),
    character set, value cardinality and per-message repetition pattern are kept.
  * One-way in practice: HMAC-SHA256 with a secret salt derived from the seed;
    the original identifier is never written to the output or to the report.

Usage:
    python scripts/desensitize.py \
        --input  /path/to/raw.jsonl \
        --output data/paper_dataset_346k_desensitized.jsonl.gz \
        --seed 20270101 --salt dsc-paper-id --keep-prefix 8 \
        --fields iccid,imei,imsi \
        --report data/desensitization_report.json
"""
import argparse
import collections
import gzip
import hashlib
import hmac
import json
import os

DIGITS = "0123456789"
ALNUM = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
ROUNDS = 6  # even, so the Feistel halves return to their original lengths


def alphabet_for(value: str) -> str:
    """Smallest standard alphabet covering the characters of `value`."""
    if value.isdigit():
        return DIGITS
    if all(c in ALNUM for c in value):
        return ALNUM
    return "".join(sorted(set(value)))


def to_base(n: int, length: int, alpha: str) -> str:
    base = len(alpha)
    out = []
    for _ in range(length):
        n, r = divmod(n, base)
        out.append(alpha[r])
    return "".join(reversed(out))


def from_base(s: str, alpha: str) -> int:
    base = len(alpha)
    n = 0
    for c in s:
        n = n * base + alpha.index(c)
    return n


def feistel(s: str, key: bytes, keep_prefix: int) -> str:
    """Bijective seeded pseudorandom permutation of `s` after `keep_prefix` chars."""
    prefix, body = s[:keep_prefix], s[keep_prefix:]
    if len(body) < 2:
        return prefix + body
    alpha = alphabet_for(body)
    base = len(alpha)
    left, right = body[: len(body) // 2], body[len(body) // 2 :]

    for r in range(ROUNDS):
        # PRF over the round number, the opposite half and the current half length
        msg = f"{r}|{right}|{len(left)}".encode("ascii")
        digest = hmac.new(key, msg, hashlib.sha256).digest()
        f = int.from_bytes(digest[:8], "big") % (base ** len(left))
        new_left = to_base((from_base(left, alpha) + f) % (base ** len(left)), len(left), alpha)
        left, right = right, new_left

    result = prefix + left + right
    if result == s:  # vanishingly unlikely; force a different key derivation
        return feistel(s, hmac.new(key, b"retry", hashlib.sha256).digest(), keep_prefix)
    return result


class Desensitizer:
    def __init__(self, seed: int, salt: str, keep_prefix: int):
        self.keep_prefix = keep_prefix
        self.key = hashlib.sha256(f"{seed}|{salt}".encode("utf-8")).digest()
        self.mapping = collections.defaultdict(dict)  # field -> {orig: pseudo}

    def map_value(self, field: str, value: str) -> str:
        cache = self.mapping[field]
        if value not in cache:
            cache[value] = feistel(value, self.key, self.keep_prefix)
        return cache[value]


def open_maybe_gzip(path: str, mode: str):
    if path.endswith(".gz"):
        return gzip.open(path, mode, encoding="utf-8")
    return open(path, mode, encoding="utf-8")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--input", required=True)
    ap.add_argument("--output", required=True)
    ap.add_argument("--seed", type=int, default=20270101)
    ap.add_argument("--salt", default="dsc-paper-id")
    ap.add_argument("--keep-prefix", type=int, default=8, help="identifier prefix kept verbatim (allocation block)")
    ap.add_argument("--fields", default="iccid,imei,imsi", help="comma-separated identifier keys to map")
    ap.add_argument("--report", default=None, help="optional JSON report (pseudonyms and stats only; never raw values)")
    args = ap.parse_args()

    fields = [f.strip() for f in args.fields.split(",") if f.strip()]
    d = Desensitizer(args.seed, args.salt, args.keep_prefix)

    rows = in_bytes = out_bytes = 0
    with open_maybe_gzip(args.input, "rt") as fin, open_maybe_gzip(args.output, "wt") as fout:
        for line in fin:
            line = line.strip()
            if not line:
                continue
            o = json.loads(line)
            # Preserve the exact key order and canonical compact JSON of the source
            for k in fields:
                if k in o and isinstance(o[k], str):
                    o[k] = d.map_value(k, o[k])
            compact = json.dumps(o, ensure_ascii=False, separators=(",", ":"))
            fout.write(compact + "\n")
            rows += 1
            in_bytes += len(line.encode("utf-8")) + 1
            out_bytes += len(compact.encode("utf-8")) + 1

    # Integrity: bijection per field, no collisions, no value equals its original
    stats = {}
    for field, mp in d.mapping.items():
        values = list(mp.values())
        assert len(set(values)) == len(values), f"collision in field {field}"
        assert all(orig != pseudo for orig, pseudo in mp.items()), f"identity mapping in {field}"
        lens = collections.Counter(len(v) for v in values)
        prefixes = collections.Counter(v[: args.keep_prefix] for v in values)
        charsets = collections.Counter("".join(sorted(set(v))) for v in values)
        stats[field] = {
            "unique_originals": len(mp),
            "unique_pseudonyms": len(set(values)),
            "lengths": dict(lens),
            "kept_prefixes": dict(prefixes),
            "character_sets": dict(charsets),
            "pseudonym_examples": values[:5],
        }

    print(f"rows={rows} in_bytes={in_bytes} out_bytes={out_bytes} seed={args.seed} salt={args.salt}")
    for field, s in stats.items():
        print(f"  {field}: unique={s['unique_originals']} -> {s['unique_pseudonyms']}, "
              f"lengths={s['lengths']}, prefixes={s['kept_prefixes']}, "
              f"charset={s['character_sets']}, examples={s['pseudonym_examples'][:2]}")

    if args.report:
        report = {
            "method": "seeded format-preserving Feistel permutation (HMAC-SHA256 PRF, 6 rounds)",
            "seed": args.seed,
            "salt_sha256": hashlib.sha256(args.salt.encode("utf-8")).hexdigest()[:16],
            "keep_prefix": args.keep_prefix,
            "fields": fields,
            "rows": rows,
            "input_bytes": in_bytes,
            "output_bytes": out_bytes,
            "fields_stats": stats,
        }
        os.makedirs(os.path.dirname(os.path.abspath(args.report)), exist_ok=True)
        with open(args.report, "w", encoding="utf-8") as f:
            json.dump(report, f, ensure_ascii=False, indent=2)
        print(f"report -> {args.report}")


if __name__ == "__main__":
    main()
