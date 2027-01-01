#!/usr/bin/env bash
# Run every compressor through the harness and dump results.
# Usage: bash scripts/run_all.sh <dataset.jsonl> [output.txt]
set -e
cd "$(dirname "$0")/.."
DS="${1:-data/sample_1k.jsonl}"
OUT="${2:-results/harness_run.txt}"
: > "$OUT"
for m in none miniz fastlz snappy lz4hc lz4 cf_dsc clh_dsc cs_dsc cm_dsc cl_dsc mf_dsc ms_dsc mlh_dsc mm_dsc ml_dsc; do
  echo "=== $m ===" >> "$OUT"
  ./harness/harness -ds "$DS" -method "$m" >> "$OUT" 2>&1
done
echo "=== zstd_fixed (dict_max 7108B) ===" >> "$OUT"
./harness/harness -ds "$DS" -method zstd_fixed -dict data/dictionary_max.dict >> "$OUT" 2>&1
echo "=== zstd_fixed (no dict) ===" >> "$OUT"
./harness/harness -ds "$DS" -method zstd_fixed_nodict >> "$OUT" 2>&1
echo "=== zstd_orig (per-packet rebuild, reproduces paper time) ===" >> "$OUT"
./harness/harness -ds "$DS" -method zstd_orig -dict data/dictionary_max.dict >> "$OUT" 2>&1
