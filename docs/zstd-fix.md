# Zstd 基线修正说明

**适用对象**：*DSC: A Compression Algorithm for JSON Communication Data in IoT*（Sen Wang, Kongwei Zhu, EIBDCT 2025, DOI: 10.1049/icp.2025.2750）Table 1 与 §4
**修正日期**：2027-01-01
- **验证环境**：Go 1.23.3，`klauspost/compress v1.17.11`（与原工程 `go.mod` 版本一致），论文脱敏全量数据集 `data/paper_dataset_346k_desensitized.jsonl.gz`（346,252 条，规范化紧凑 JSON 25.36 MiB，avg 76.80 B）

---

## 1. 问题是什么

原 `benchmark/zstand/zstd.go` 的写法是**每条报文都新建一次 encoder 和 decoder**：

```go
func Compress(jsonStr string, dict []byte) ([]byte, error) {
    encoder, err := zstd.NewWriter(nil, zstd.WithEncoderDict(dict)) // 每条都建！
    ...
    defer encoder.Close()
    compressedData := encoder.EncodeAll([]byte(jsonStr), nil)
    return compressedData, nil
}
func Decompress(compressedData []byte, dict []byte) ([]byte, error) {
    decoder, err := zstd.NewReader(nil, zstd.WithDecoderDicts(dict)) // 每条都建！
    ...
    defer decoder.Close()
    return decoder.DecodeAll(compressedData, nil)
}
```

而 `UniDscTest / UniLossTest` 的计时把整个 `t.compress()` / `t.decompress()` 函数包在里面，所以 346,252 次 ×（建 encoder + 加载 7KB 字典 + 建 decoder）全部算进 Time。

- 结果：Time = **1175.18 s**，AvgTPS = **0.02 MB/s**，TRR = **0.01**
- 折合每条 **3.39 ms**，吞吐 **26 KB/s**；这不是 zstd 的速度，是每次构造对象的开销。

**压缩率不受影响**（SpaSaving 只取决于输入字节数与压缩后字节数），所以 **33.36% / Ratio 1.50 是对的**。

---

## 2. 怎么改

在循环外只创建一次 encoder/decoder，循环里复用（`EncodeAll`/`DecodeAll` 可并发调用）：

```go
type Codec struct {
    enc *zstd.Encoder
    dec *zstd.Decoder
}

func NewCodec(dict []byte) (*Codec, error) {
    enc, err := zstd.NewWriter(nil, zstd.WithEncoderDict(dict))
    if err != nil { return nil, err }
    dec, err := zstd.NewReader(nil, zstd.WithDecoderDicts(dict))
    if err != nil { enc.Close(); return nil, err }
    return &Codec{enc: enc, dec: dec}, nil
}

func (c *Codec) Compress(jsonStr string) ([]byte, error) {
    return c.enc.EncodeAll([]byte(jsonStr), nil), nil
}
func (c *Codec) Decompress(b []byte) ([]byte, error) {
    return c.dec.DecodeAll(b, nil)
}
func (c *Codec) Close() { c.enc.Close(); c.dec.Close() }
```

基准入口相应改为：

```go
codec, err := zstand.NewCodec(dict)   // 只在测试开始前建一次
defer codec.Close()
for _, s := range dataset {
    t0 := time.Now()
    c, err := codec.Compress(s)
    t1 := time.Now()
    d, err := codec.Decompress(c)
    t2 := time.Now()
    // …累加 t1-t0、t2-t1，其余统计逻辑不变
}
```

复现代码见 `harness/main.go` 与 `benchmark/zstand/zstd_fixed.go`（`-method zstd_orig` 跑原写法、`-method zstd_fixed -dict data/dictionary_max.dict` 跑修正写法）

---

## 3. 修正前后实测（同一台机器、同一字典 `dictionary_max.dict` 7,108B）

| 指标 | 论文报告（原写法） | 原写法本次复跑 | 修正后（复用对象） | 变化 |
|---|---|---|---|---|
| SpaSaving | 33.36% | **33.36%** | **33.36%** | 不变 |
| Ratio | 1.50 | 1.50 | 1.50 | 不变 |
| Time | 1175.18 s | **780.78 s** | **3.78 s** | 快约 **206 倍**（本机口径） |
| AvgTPS | 0.02 MB/s | 0.03 MB/s | **6.71 MB/s** | 约 310 倍 |
| TRR | 0.01 | 0.02 | **4.47** | 约 310 倍 |

（本机 CPU 比原实验机 i7-9750H 快；原写法复跑 780.78s 与原报告 1175.18s 同一量级，修正后 3.78s。论文引用时用原实验机重测值为准。）

其他配置对照（全量 346,252 条）：

| 配置 | SpaSaving | Time | 说明 |
|---|---|---|---|
| 同域 `dictionary_max.dict`（7,108B），复用 | 33.36% | 3.78 s | **论文文字所述同域 Train 字典对应的配置** |
| 归档 `b_test.go` 实际加载的 `dictionary_file_gas`（112,640B，燃气域），复用 | 4.79% | 66.74 s | 异域字典，压不动肉鸭数据；与 33.36% 对不上 |
| 无字典，复用 | 10.00% | 1.70 s | — |

> 说明：当前归档 `b_test.go:316` 加载的是 `dictionary_file_gas`（1 月 17 日改），而 `result.csv` 生成于 1 月 4 日；能复现 33.36% 的是 `dictionary_max.dict`。归档代码需改回 `dictionary_max.dict` 才能与论文表格一致。

---

## 4. 对论文结论的影响

修正后与 CF-DSC 对照（同机）：

| 指标 | CF-DSC | Zstd（修正后） | 谁赢 |
|---|---|---|---|
| SpaSaving | 64.05% | 33.36% | CF-DSC，高 92%，**不变** |
| Ratio | 2.78 | 1.50 | CF-DSC，约 1.85 倍 |
| Time | 5.05 s | 3.78 s | Zstd 快约 25% |
| AvgTPS | 5.02 MB/s | 6.71 MB/s | Zstd |
| TRR | 1.80 | 4.47 | Zstd，约 2.5 倍 |

- **核心论点不变**：CF-DSC 空间节省率最高，比 Zstd 高 92%、比 LZ4HC 高 171.85%。
- **需改的表述**：
  1. 论文表 1：Zstd 行 Time 1175.18 → 3.78s（重测值）、AvgTPS 0.02 → 6.71、TRR 0.01 → 4.47；
  2. 论文 §4 p.3：“dictionary-based algorithms, such as Z-Standard, generally exhibit longer compression and decompression times, but lower throughput” —— 删除或改为“与 CF-DSC 相比，Zstd 耗时更短、吞吐更高，但空间节省率低”；
  3. 论文 §4 中“CF-DSC 以时间换空间”仍成立（相对 Snappy/FastLZ），但不再能把 Zstd 当作“慢”的对照。

> **补充说明**：上述 33.36% 对应论文随附的 7,108 B 字典 `data/dictionary_max.dict`。若使用 Python `zstandard` 在论文域训练集上重新训练 8 KB JSON 字典，纯 JSON + Zstd 在留出集可达 64.94%、全量集可达 66.18%（详见 `results/cz_dsc_experiment.json`）。因此 CF-DSC 的核心优势在于零训练冷启动与免字节级统计字典同步，而非宣称在所有 Zstd 字典配置下压倒性领先压缩率。

---

## 5. 复跑命令（已执行，可复现）

```bash
go build -o harness/harness ./harness
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method zstd_orig  -dict data/dictionary_max.dict   # 原写法：数百秒级, 33.36%
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method zstd_fixed -dict data/dictionary_max.dict   # 复用对象：秒级, 33.36%
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method zstd_fixed_nodict                            # 无字典：10.00%
```

完整 17 项复现记录见 `results/repro_results.txt`。
