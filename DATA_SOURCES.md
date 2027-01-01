# 数据来源与许可声明 / Data Sources & Licensing

本仓库仅随 Git 分发**体积小、许可清晰、可直接复现核心实验**的数据文件；大体积规模梯度（50/75/100/500 MB）与行业放大集由 `scripts/` 一键生成。

## 1. 学术来源 / Academic Sources

- **Paper**: Sen Wang, Kongwei Zhu, *DSC: A Compression Algorithm for JSON Communication Data in IoT*, EIBDCT 2025, IET Conference Proceedings, DOI: [10.1049/icp.2025.2750](https://doi.org/10.1049/icp.2025.2750).
- Code is released under the MIT License (cleaned, desensitized, and updated with post-publication engineering improvements); paper errata and timing fixes are documented in `ERRATA.md` and `docs/zstd-fix.md`.

## 2. 随仓库分发的数据文件（Bundled）

| 文件 | 规模 | 来源与许可 |
|---|---|---|
| `data/paper_dataset_346k_desensitized.jsonl.gz` | 346,252 行，134 KB (.gz) | 论文肉鸭棚真实采集报文的**脱敏版**。`iccid` 经 `scripts/desensitize.py`（HMAC-SHA256 6 轮 Feistel 保格式双射）替换，不含真实设备号。按 **CC BY 4.0** 发布（引用请注明论文 DOI: `10.1049/icp.2025.2750`）。 |
| `data/sample_1k.jsonl` | 1,000 行，68 KB | 上述脱敏论文集的前 1,000 条切片，CC BY 4.0。 |
| `data/dictionary_max.dict`、`data/dictionary_low.dict` | 7,108 B / 677 B | 基于上述脱敏数据训练的 Zstd 字典，内嵌片段已同步脱敏，CC BY 4.0。 |
| `data/benchmark/github_smartlight_raw.jsonl.gz` | 3,836 行，75 KB | 源自 GitHub `Gabs313/A-Modular-Edge-IoT-based-Architecture-for-Smart-Public-Lighting-Infrastructure`（**MIT License**），由 CSV 转类型化 JSONL。 |
| `data/benchmark/github_ev_raw.jsonl.gz` | 293 行，22 KB | 源自原 GitHub `chargeprice/open-ev-data`（**MIT License**, Copyright © 2019 Niklas Hösl）的 293 条车型记录转换快照。说明：截至本发布日，GitHub 上 `chargeprice/open-ev-data` 路径已不再公开列出，故将转换后的原始快照随本仓库按 MIT 附带并保留原版权归属。 |

## 3. 由脚本生成的数据（Not Bundled in Git）

- **论文域规模梯度与 6 大行业合成数据**（`smart_meter`, `vehicle`, `env`, `plc`, `wearable`, `smart_home`）：由 `scripts/gen_datasets.py` 程序化生成，CC BY 4.0。
- **GitHub 数据集 50 MB 放大版**：`scripts/import_github_datasets.py` 默认读取上述本地自带快照整行重采样生成（离线可用），加 `--refresh-github` 时重新从 GitHub 在线拉取（路灯仓库仍在线时）。
- **DataCastle 烟雾检测数据**（`smoke_real`）：源自 DataCastle「烟雾检测 IoT 数据」（`smoke_detection_iot.csv`, dataset id=2164, <https://www.datacastle.cn/dataset_description.html?type=dataset&id=2164>）。因平台再分发条款限制，本仓库不附带原 CSV，使用者下载后通过 `python scripts/gen_datasets.py --profile smoke_real --csv <path> ...` 转换。
- **ETDataset（ETTh1 / ETTm1）**：源自 `zhouhaoyi/ETDataset`，许可为 **CC BY-ND 4.0**（引用 Haoyi Zhou et al., *Informer*, AAAI 2021, arXiv:2012.07436）。**本仓库不分发其任何数据文件**，仅在基准表中公布压缩统计指标。如需本地复现：`python scripts/import_github_datasets.py --with-ett`（或 `--ett-source /path/to/ETT-small`），`.gitignore` 已排除相关文件。

## 4. 许可汇总 / License Summary

- **代码**：MIT License（见 `LICENSE`）。
- **论文脱敏数据、样例与合成数据**：CC BY 4.0（需署名并给出论文 DOI）。
- **第三方组件与第三方数据集**：保留各自原许可，见 `NOTICE`。
- **绝不包含的内容**：真实 ICCID/IMEI/IMSI、手机号、养殖场名称、生产数据库转储、EMQX 备份、任何真实服务器地址或账号密码。
