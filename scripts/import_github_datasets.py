#!/usr/bin/env python3
"""Convert public GitHub datasets into the unified JSONL benchmark format.

Sources (all originally hosted on GitHub; see DATA_SOURCES.md):
  1. Gabs313/A-Modular-Edge-IoT-based-Architecture-for-Smart-Public-Lighting-Infrastructure
     (MIT) — smart streetlight IoT telemetry CSVs, fetched via GitHub API raw+json.
  2. chargeprice/open-ev-data (MIT) — electric-vehicle dataset JSON.
  3. zhouhaoyi/ETDataset (CC BY-ND 4.0) — electricity transformer time series;
     used locally for benchmarking only, NOT redistributed (gitignored).

Each source produces a verbatim JSONL file and a 50 MB same-distribution
resampled expansion (whole-row resampling preserves per-field distributions).
"""
import argparse
import csv
import glob
import gzip
import json
import os
import random

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ARCHIVE = os.environ.get("DSC_DATA_ARCHIVE", "")
BDIR = os.path.join(ROOT, "data", "benchmark")


def typed(v):
    if v is None or v == "":
        return None
    if v == "True":
        return True
    if v == "False":
        return False
    try:
        return int(v)
    except ValueError:
        pass
    try:
        f = float(v)
        return f
    except ValueError:
        return v


def clean(obj):
    return {k: v for k, v in obj.items() if v is not None}


def write_jsonl_gz(path, rows):
    with gzip.open(path, "wt", encoding="utf-8", compresslevel=1) as f:
        for o in rows:
            f.write(json.dumps(o, ensure_ascii=False, separators=(",", ":")) + "\n")
    return os.path.getsize(path)


def _github_raw(repo, path, branch=None):
    """Fetch a raw file via GitHub REST API with retry, cached locally."""
    import time
    import urllib.request
    cache = os.path.join(ROOT, "data", "github_raw", repo.replace("/", "__"), path.replace("/", "__"))
    if os.path.exists(cache):
        with open(cache, "rb") as f:
            return f.read()
    ref = f"?ref={branch}" if branch else ""
    url = f"https://api.github.com/repos/{repo}/contents/{path}{ref}"
    last_err = None
    for attempt in range(4):
        try:
            req = urllib.request.Request(url, headers={
                "Accept": "application/vnd.github.raw+json",
                "User-Agent": "dsc-dataset-fetcher",
            })
            with urllib.request.urlopen(req, timeout=60) as resp:
                data = resp.read()
            os.makedirs(os.path.dirname(cache), exist_ok=True)
            with open(cache, "wb") as f:
                f.write(data)
            return data
        except Exception as e:
            last_err = e
            time.sleep(1.5 * (attempt + 1))
    raise RuntimeError(f"failed to fetch {url}: {last_err}")


def _read_local_raw_gz(label):
    p = os.path.join(BDIR, label + ".jsonl.gz")
    if not os.path.exists(p):
        return None
    rows = []
    with gzip.open(p, "rt", encoding="utf-8") as f:
        for line in f:
            if line.strip():
                rows.append(line.strip())
    return rows or None


def load_smartlight(refresh=False):
    if not refresh:
        cached = _read_local_raw_gz("github_smartlight_raw")
        if cached is not None:
            return [json.loads(r) for r in cached]
    repo = "Gabs313/A-Modular-Edge-IoT-based-Architecture-for-Smart-Public-Lighting-Infrastructure"
    import io
    import time
    import urllib.request
    meta_url = f"https://api.github.com/repos/{repo}"
    req = urllib.request.Request(meta_url, headers={"User-Agent": "dsc-dataset-fetcher"})
    with urllib.request.urlopen(req, timeout=60) as resp:
        branch = json.loads(resp.read().decode("utf-8"))["default_branch"]
    tree_url = f"https://api.github.com/repos/{repo}/git/trees/{branch}?recursive=1"
    req = urllib.request.Request(tree_url, headers={"User-Agent": "dsc-dataset-fetcher"})
    with urllib.request.urlopen(req, timeout=60) as resp:
        tree = json.loads(resp.read().decode("utf-8")).get("tree", [])
    rows = []
    for item in tree:
        rel = item.get("path", "")
        if rel.startswith("data/") and rel.lower().endswith(".csv"):
            raw = _github_raw(repo, rel, branch).decode("utf-8-sig")
            for r in csv.DictReader(io.StringIO(raw)):
                o = clean({k: typed(v) for k, v in r.items()})
                if o:
                    rows.append(o)
    if not rows:
        raise SystemExit("No smart-light CSV rows fetched; check network access to api.github.com")
    return rows


def load_ev(refresh=False):
    # Original repo chargeprice/open-ev-data (MIT, (c) 2019 Niklas Hösl) is no longer
    # publicly listed; we ship the converted 293-record snapshot locally.
    if not refresh:
        cached = _read_local_raw_gz("github_ev_raw")
        if cached is not None:
            return cached
    raw = _github_raw("chargeprice/open-ev-data", "data/ev-data.json")
    d = json.loads(raw.decode("utf-8"))
    return [json.dumps(o, ensure_ascii=False, separators=(",", ":")) for o in d["data"]]


def load_ett(name, base=None):
    if base:
        p = os.path.join(base, "ETDataset", "ETT-small", name + ".json")
        if not os.path.exists(p):
            alt = os.path.join(base, name + ".json")
            p = alt if os.path.exists(alt) else p
        d = json.load(open(p, encoding="utf-8"))
    else:
        raw = _github_raw("zhouhaoyi/ETDataset", f"ETT-small/{name}.json", "main")
        d = json.loads(raw.decode("utf-8"))
    return [json.dumps(o, ensure_ascii=False, separators=(",", ":")) for o in d]


def expand(rows, target_mb, seed):
    """Whole-row resampling to target uncompressed MB, preserving field distributions."""
    rng = random.Random(seed)
    if not isinstance(rows[0], str):
        pool = [json.dumps(o, ensure_ascii=False, separators=(",", ":")) for o in rows]
    else:
        pool = rows
    avg = sum(len(s.encode("utf-8")) + 1 for s in pool) / len(pool)
    n = max(1, int(target_mb * 1_000_000 / avg))
    return [pool[rng.randrange(len(pool))] for _ in range(n)]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--target-mb", type=float, default=50)
    ap.add_argument("--ett-source", default=None,
                    help="local ETT-small dir containing ETTh1.json/ETTm1.json (CC BY-ND 4.0); enables ETT benchmark generation")
    ap.add_argument("--with-ett", action="store_true",
                    help="generate ETT datasets (uses --ett-source if given, otherwise fetches online; data is NOT redistributed by us)")
    ap.add_argument("--refresh-github", action="store_true",
                    help="re-fetch source files from GitHub instead of reading bundled raw snapshots")
    args = ap.parse_args()
    os.makedirs(BDIR, exist_ok=True)

    sl = load_smartlight(refresh=args.refresh_github)
    ev = load_ev(refresh=args.refresh_github)
    jobs = [
        ("github_smartlight_raw", sl, None),
        ("github_smartlight_50m", sl, 401),
        ("github_ev_raw", ev, None),
        ("github_ev_50m", ev, 402),
    ]
    if args.with_ett or args.ett_source:
        jobs += [
            ("ett_h1_50m", load_ett("ETTh1", args.ett_source), 403),
            ("ett_m1_50m", load_ett("ETTm1", args.ett_source), 404),
        ]
    for label, rows, seed in jobs:
        if seed is None:
            out = rows if isinstance(rows[0], str) else [
                json.dumps(o, ensure_ascii=False, separators=(",", ":")) for o in rows]
        else:
            out = expand(rows, args.target_mb, seed)
        path = os.path.join(BDIR, label + ".jsonl.gz")
        if isinstance(out[0], str):
            with gzip.open(path, "wt", encoding="utf-8", compresslevel=1) as f:
                for s in out:
                    f.write(s + "\n")
            size = os.path.getsize(path)
        else:
            size = write_jsonl_gz(path, out)
        print(f"{label:26s} rows={len(out):>7d} gz={size:>9d} B", flush=True)


if __name__ == "__main__":
    main()
