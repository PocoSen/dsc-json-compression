#!/usr/bin/env python3
"""Streaming generator for size-scaled and multi-industry JSONL benchmarks.

All generated datasets are synthetic (except `smoke_real`, which resamples the
public DataCastle SmokeDetection IoT CSV listed in DATA_SOURCES.md). Every row
is a compact JSON object; the target size refers to the sum of compact JSON
bytes (excluding newlines), matching the harness `DATASET totalBytes` metric.

Usage:
    python scripts/gen_datasets.py --profile paper --target-mb 500 \
        --base data/paper_dataset_346k_desensitized.jsonl.gz \
        --out data/benchmark/paper_500m.jsonl.gz --seed 101
"""
import argparse
import csv
import gzip
import json
import os
import random
import time
from collections import Counter, defaultdict

ALNUM = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"


def dumps(o):
    return json.dumps(o, ensure_ascii=False, separators=(",", ":"))


def open_maybe_gzip(path, mode):
    if path.endswith(".gz"):
        return gzip.open(path, mode, encoding="utf-8")
    return open(path, mode, encoding="utf-8")


def id_pool(rng, prefix, n, length, alpha="0123456789"):
    ids = []
    for _ in range(n):
        ids.append(prefix + "".join(rng.choice(alpha) for _ in range(length - len(prefix))))
    return ids


def weighted_choice(rng, seq):
    """Zipf-ish skew: a few devices emit most messages, like real IoT fleets."""
    idx = int((rng.random() ** 2.2) * len(seq))
    return seq[min(idx, len(seq) - 1)]


# ---------------------------------------------------------------------------
# Paper-domain profile: resample from the desensitised paper dataset so that
# schema, key order, message-type mix and numeric ranges stay faithful.
# ---------------------------------------------------------------------------
class PaperModel:
    def __init__(self, path):
        self.rows = []
        self.num = defaultdict(list)
        self.strs = defaultdict(set)
        self.typ = Counter()
        with open_maybe_gzip(path, "rt") as f:
            for line in f:
                line = line.strip()
                if not line:
                    continue
                o = json.loads(line)
                self.rows.append(o)
                self.typ[o.get("type")] += 1
                for k, v in o.items():
                    if isinstance(v, bool):
                        continue
                    if isinstance(v, (int, float)):
                        self.num[k].append(v)
                    elif isinstance(v, str):
                        self.strs[k].add(v)
        self.rng = {k: (min(v), max(v)) for k, v in self.num.items()}
        self.templates = defaultdict(list)
        for o in self.rows:
            k = o.get("type")
            if len(self.templates[k]) < 200:
                self.templates[k].append(o)
        self.type_keys = list(self.typ.keys())
        self.type_weights = [self.typ[k] for k in self.type_keys]

    def mutate(self, v, k):
        if isinstance(v, bool):
            return v
        if isinstance(v, int):
            lo, hi = self.rng.get(k, (0, 10))
            if lo == hi:
                lo, hi = lo - 1, hi + 1
            return int(round(random.uniform(lo, hi)))
        if isinstance(v, float):
            lo, hi = self.rng.get(k, (0.0, 100.0))
            if lo == hi:
                lo, hi = lo * 0.8, hi * 1.2 + 1
            return round(random.uniform(lo, hi), 2)
        if isinstance(v, str):
            # Keep identifier format: allocation prefix + exact digit/letter composition
            if len(v) >= 12 and all(c in ALNUM for c in v):
                keep = 8
                tail = list(v[keep:])
                random.shuffle(tail)
                return v[:keep] + "".join(tail)
            pool = list(self.strs.get(k) or [v])
            return random.choice(pool)
        if isinstance(v, list):
            return [self.mutate(x, k + ".el") for x in v]
        if isinstance(v, dict):
            return {kk: self.mutate(vv, kk) for kk, vv in v.items()}
        return v

    def row(self, rng):
        t = rng.choices(self.type_keys, weights=self.type_weights, k=1)[0]
        tmpl = rng.choice(self.templates[t])
        return {k: (v if k == "type" else self.mutate(v, k)) for k, v in tmpl.items()}


# ---------------------------------------------------------------------------
# Multi-industry synthetic profiles
# ---------------------------------------------------------------------------
def make_profiles(rng):
    meter_ids = id_pool(rng, "86537401", 40, 16)
    meter_sns = id_pool(rng, "SM2024", 40, 10, ALNUM)
    veh_ids = id_pool(rng, "LGBF1AE0RZ", 40, 17, ALNUM)
    env_ids = id_pool(rng, "ENV-0531-", 30, 14, ALNUM)
    plc_ids = id_pool(rng, "PLC-", 24, 7, ALNUM)
    wear_ids = id_pool(rng, "BLE-8C:4F:", 30, 17, "0123456789ABCDEF")
    home_ids = id_pool(rng, "HOME-1204-", 30, 16, ALNUM)

    def smart_meter():
        u = round(rng.uniform(215.0, 228.0), 1)
        i = round(rng.uniform(0.3, 12.5), 2)
        return {
            "type": 3,
            "meterId": weighted_choice(rng, meter_ids),
            "ts": 1735689600 + rng.randint(0, 86400),
            "u": u,
            "i": i,
            "p": round(u * i * rng.uniform(0.95, 1.0), 1),
            "pf": round(rng.uniform(0.90, 1.0), 2),
            "energy": round(rng.uniform(1000.0, 99999.0), 2),
            "voltageL2": round(u + rng.uniform(-2.0, 2.0), 1),
            "voltageL3": round(u + rng.uniform(-2.0, 2.0), 1),
            "freq": round(rng.uniform(49.95, 50.05), 2),
            "relay": rng.choice([0, 1, 1, 1, 1]),
            "alarm": rng.choice([0, 0, 0, 0, 0, 1, 2, 4]),
            "sn": weighted_choice(rng, meter_sns),
        }

    def vehicle():
        return {
            "type": 7,
            "vid": weighted_choice(rng, veh_ids),
            "ts": 1735689600 + rng.randint(0, 86400),
            "lat": round(rng.uniform(34.60, 34.95), 6),
            "lon": round(rng.uniform(118.10, 118.45), 6),
            "spd": rng.randint(0, 120),
            "hdg": rng.randint(0, 359),
            "odo": round(rng.uniform(1000.0, 180000.0), 1),
            "fuel": rng.randint(5, 100),
            "bat": round(rng.uniform(11.5, 14.4), 1),
            "tp1": round(rng.uniform(2.1, 2.7), 1),
            "tp2": round(rng.uniform(2.1, 2.7), 1),
            "tp3": round(rng.uniform(2.1, 2.7), 1),
            "tp4": round(rng.uniform(2.1, 2.7), 1),
            "gps": rng.choice([1, 1, 1, 1, 0]),
            "alarm": rng.choice([0, 0, 0, 0, 8, 16]),
            "geo": rng.choice(["CN-SD", "CN-JS", "CN-ZJ", "CN-GD"]),
        }

    def env():
        return {
            "type": 2,
            "sid": weighted_choice(rng, env_ids),
            "ts": 1735689600 + rng.randint(0, 86400),
            "temp": round(rng.uniform(-5.0, 42.0), 2),
            "hum": round(rng.uniform(20.0, 95.0), 2),
            "pm25": round(rng.uniform(0.0, 250.0), 1),
            "pm10": round(rng.uniform(0.0, 400.0), 1),
            "co2": rng.randint(380, 2000),
            "h2": rng.randint(10000, 18000),
            "ethanol": rng.randint(15000, 25000),
            "pres": round(rng.uniform(930.0, 1030.0), 3),
            "voc": rng.choice([0, 0, 0, 1, 2]),
            "wind": round(rng.uniform(0.0, 12.0), 1),
            "rain": round(rng.uniform(0.0, 25.0), 1),
            "alarm": rng.choice([0, 0, 0, 0, 1]),
        }

    def plc():
        temp = round(rng.uniform(60.0, 95.0), 1)
        return {
            "type": 5,
            "line": weighted_choice(rng, plc_ids),
            "ts": 1735689600 + rng.randint(0, 86400),
            "run": rng.choice([1, 1, 1, 1, 0]),
            "mode": rng.choice(["AUTO", "AUTO", "AUTO", "MANUAL"]),
            "speed": rng.randint(1200, 1600),
            "fan_1": rng.randint(0, 1),
            "fan_2": rng.randint(0, 1),
            "fan_3": rng.randint(0, 1),
            "fan_4": rng.randint(0, 1),
            "fan_5": rng.randint(0, 1),
            "fan_6": rng.randint(0, 1),
            "fan_7": rng.randint(0, 1),
            "warmState": rng.choice([0, 1, 1, 1]),
            "temp_1": temp,
            "temp_2": round(temp + rng.uniform(-2.0, 2.0), 1),
            "targetTemp": 80,
            "pressure": round(rng.uniform(3.0, 6.0), 2),
            "current": round(rng.uniform(8.0, 18.0), 2),
            "alarmWord": rng.choice(["A0=0B0=0C0=0", "A0=0B0=0C0=0", "A0=1B0=0C0=0"]),
        }

    def wearable():
        return {
            "type": 1,
            "did": weighted_choice(rng, wear_ids),
            "ts": 1735689600 + rng.randint(0, 86400),
            "hr": rng.randint(52, 168),
            "spo2": rng.randint(92, 100),
            "steps": rng.randint(0, 25000),
            "cal": round(rng.uniform(100.0, 900.0), 1),
            "temp": round(rng.uniform(35.8, 38.2), 1),
            "sleep": rng.choice([0, 1]),
            "mode": rng.choice(["RUN", "WALK", "IDLE", "IDLE"]),
            "bat": rng.randint(10, 100),
            "signal": rng.randint(-95, -45),
            "sync": 1,
        }

    def smart_home():
        return {
            "type": 4,
            "hid": weighted_choice(rng, home_ids),
            "ts": 1735689600 + rng.randint(0, 86400),
            "room": rng.choice(["living", "bedroom", "kitchen", "bath"]),
            "dev": rng.choice(["ac", "light", "heater", "curtain"]),
            "on": rng.choice([0, 1, 1]),
            "setTemp": rng.randint(16, 30),
            "curTemp": round(rng.uniform(16.0, 32.0), 1),
            "power": round(rng.uniform(0.0, 1500.0), 1),
            "hum": round(rng.uniform(30.0, 80.0), 1),
            "mode": rng.choice(["cool", "heat", "auto", "off"]),
            "fan": rng.randint(0, 3),
            "timer": rng.choice([0, 0, 0, 15, 30, 60]),
            "err": rng.choice([0, 0, 0, 0, 1]),
        }

    return {
        "smart_meter": smart_meter,
        "vehicle": vehicle,
        "env": env,
        "plc": plc,
        "wearable": wearable,
        "smart_home": smart_home,
    }


class SmokeRealModel:
    """Public DataCastle SmokeDetection CSV -> JSONL, preserving per-column distributions."""

    def __init__(self, csv_path):
        with open(csv_path, "r", encoding="utf-8-sig", newline="") as f:
            rd = csv.DictReader(f)
            self.fields = [k if k else "idx" for k in rd.fieldnames]
            self.rows = []
            for r in rd:
                o = {}
                for k, v in r.items():
                    key = k if k else "idx"
                    try:
                        o[key] = int(v) if "." not in v else round(float(v), 3)
                    except ValueError:
                        o[key] = v
                self.rows.append(o)
        self.cols = defaultdict(list)
        for o in self.rows:
            for k, v in o.items():
                self.cols[k].append(v)

    def raw_row(self, i):
        """Verbatim conversion of one CSV row (no resampling)."""
        return dict(self.rows[i % len(self.rows)])

    def row(self, rng):
        """Resample each column from its observed values (exact empirical distribution)."""
        base = rng.choice(self.rows)
        o = {}
        for k in self.fields:
            o[k] = rng.choice(self.cols[k]) if self.cols.get(k) else base.get(k)
        o["UTC"] = base["UTC"] + rng.randint(0, 3600)
        return o


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--profile", required=True)
    ap.add_argument("--target-mb", type=float, required=True, help="target compact JSON size in decimal MB")
    ap.add_argument("--out", required=True)
    ap.add_argument("--seed", type=int, default=20270101)
    ap.add_argument("--base", default="data/paper_dataset_346k_desensitized.jsonl.gz")
    ap.add_argument("--csv", default=None, help="path to DataCastle smoke_detection_iot.csv (required for --profile smoke_real)")
    ap.add_argument("--verbatim", action="store_true", help="smoke_real: verbatim CSV->JSONL conversion (no resampling)")
    args = ap.parse_args()

    rng = random.Random(args.seed)
    random.seed(args.seed)  # PaperModel.mutate uses the module-level RNG
    target = int(args.target_mb * 1_000_000)
    if args.profile == "paper":
        model = PaperModel(args.base)
    elif args.profile == "smoke_real":
        if not args.csv or not os.path.exists(args.csv):
            raise SystemExit("--profile smoke_real requires --csv pointing to DataCastle smoke_detection_iot.csv (see DATA_SOURCES.md)")
        model = SmokeRealModel(args.csv)
    else:
        profiles = make_profiles(rng)
        if args.profile not in profiles:
            raise SystemExit(f"unknown profile: {args.profile}")
        model = profiles[args.profile]

    os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
    t0 = time.time()
    total = rows = 0
    verbatim = args.verbatim and hasattr(model, "raw_row")
    with gzip.open(args.out, "wt", encoding="utf-8", compresslevel=1) as f:
        while (rows < len(model.rows) if verbatim else total < target):
            o = model.raw_row(rows) if verbatim else (model.row(rng) if not callable(model) else model())
            s = dumps(o)
            f.write(s + "\n")
            total += len(s.encode("utf-8"))
            rows += 1
    print(f"profile={args.profile} seed={args.seed} rows={rows} compact_bytes={total} "
          f"avg={total / rows:.2f} gzip_bytes={os.path.getsize(args.out)} "
          f"wall={time.time() - t0:.1f}s out={args.out}")
    print("sample:", dumps(o)[:300])


if __name__ == "__main__":
    main()
