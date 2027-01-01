# DSC — 面向物联网短 JSON 报文的动态字典压缩框架与云边协同中间件

[English](README_EN.md) · [在线演示页](https://pocosen.github.io/dsc-json-compression/) · [设计原理](#二核心算法原理从一条-json-看懂-d--s--c) · [云边协议](#三云边动态字典协同与传输协议) · [快速上手](#五快速上手) · [实测基准](#六实测基准与工程选型) · [数据来源](DATA_SOURCES.md) · [论文勘误](ERRATA.md)

[![Go](https://img.shields.io/badge/Go-%3E%3D1.22-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/Code-MIT-green.svg)](LICENSE)
[![Data: CC BY 4.0](https://img.shields.io/badge/Data-CC%20BY%204.0-lightgrey.svg)](DATA_SOURCES.md)
[![DOI](https://img.shields.io/badge/Paper-10.1049%2Ficp.2025.2750-blue.svg)](https://doi.org/10.1049/icp.2025.2750)

**DSC**（**D**ictionary Substitution + **S**erialization + **C**ompression）是一套面向物联网云边交互场景的**无损 JSON 压缩算法框架**与**动态字典协同软件系统**。它针对 4G Cat.1 / DTU 等按流量计费、终端资源受限、单条 JSON 极短（几十至数百字节）且字段结构相对稳定的通信场景设计，包含：

- **可插拔的 Go 压缩算法框架与 11 个内置实例**（`model/`、`instance/`、`dictionary/`）：将 JSON 压缩解耦为「键字典替换 → 二进制序列化 → 轻量无损压缩」三阶段，支持自由组合 CBOR / MessagePack 与 FastLZ / Snappy / LZ4 / LZ4HC / zlib / Zstd。
- **云边动态字典协同中间件**（`decoder-go/`、`encoder-lua/`）：设备支持 **0 号空字典零训练冷启动**，CBOR 原生支持整数键与字符串新键**同帧混排**；云端解码时实时统计键频，通过 **FLWS 频长加权评分算法** 在线生成新字典，并借助 **8 槽版本环** 与 MQTT 精准自愈下发实现滚动升级不断链。

> 本仓库基于论文 *DSC: A Compression Algorithm for JSON Communication Data in IoT*（Sen Wang, Kongwei Zhu, EIBDCT 2025, IET Conference Proceedings, DOI: [10.1049/icp.2025.2750](https://doi.org/10.1049/icp.2025.2750)）持续演进，补充了 CZ-DSC 等扩展实例、跨行业基准矩阵与工程化改进。论文原文相关的勘误与实现修正详见 [`ERRATA.md`](ERRATA.md)。

---

## 一、为什么需要 DSC？

在智慧农业、工业采集、市政监测等物联网场景中，边缘终端（如 4G Cat.1 模组 / DTU）通过蜂窝网络周期性上报 JSON 遥测报文。以论文真实采集的智慧肉鸭棚数据集为例，346,252 条紧凑 JSON 报文平均每条仅 **76.80 字节**，最短仅 **41 字节**。

面对这类「单条极短、高频上报、键名高度重复」的 JSON 流量，常见方案各有瓶颈：

| 方案 | 优势 | 在短 JSON 物联网场景下的痛点 |
|---|---|---|
| **直接无损压缩**（FastLZ / Snappy / LZ4） | 无需维护字典，零运维成本 | 单条报文内部重复极少，无法利用跨报文的键名冗余；76.8 B 报文上仅节省约 **21%～24%**，LZ4 带帧头甚至膨胀为 **-4.63%** |
| **字节级统计字典压缩**（如 Zstd + 8 KB 字典） | 同域训练充分时压缩率很高 | 依赖离线采集样本训练 ~8 KB 统计模型，且**云边必须逐字节一致**；新业务字段上线或跨场景复用时需重训重推，错域字典甚至劣于无字典 |
| **手工静态键表** | 键名压缩直接有效 | 字段表硬编码在固件中，业务新增传感器或字段迭代后，新键无法获得压缩收益，版本演进僵化 |

**DSC 的核心思路**是把「字典的维护粒度」从**字节级统计模型**降维到**轻量级 Schema 键名映射表**（仅几十到几百字节），并将字典的生成、版本轮换与容错下发内建为云边协议的一部分：

- **零训练冷启动**：不需要提前准备训练语料，设备出厂携带空的 0 号字典即可压缩通信；
- **新增字段零丢包**：已映射键编码为整数、未映射新键保留字符串，在同一个 CBOR 对象内共存；
- **随流量在线生长**：云端边解码边统计键频，按需仅向包含未编码键的设备定向补发字典；
- **版本环平滑兼容**：帧头携带 3 bit 字典版本号，云端保留历史槽位，新旧版本设备与在途旧帧同时可解。

---

## 二、核心算法原理：从一条 JSON 看懂 D → S → C

DSC 将单条 JSON 报文的无损压缩分解为三个正交阶段：

$$\text{JSON 文本} \xrightarrow{\text{Jloads}} \text{JSON 对象} \xrightarrow{\textbf{D}\text{ 键字典替换}} \text{整数键对象} \xrightarrow{\textbf{S}\text{ 序列化}} \text{紧凑二进制} \xrightarrow{\textbf{C}\text{ 无损压缩}} \text{压缩载荷}$$

解压时按完全对称的逆流程 $\text{C}^{-1} \rightarrow \text{S}^{-1} \rightarrow \text{D}^{-1} \rightarrow \text{Jdumps}$ 还原出语义等价的原始 JSON。

### 2.1 三阶段拆解与真实字节演进

以论文脱敏数据集中的两条真实上报报文为例，观察旗舰实例 **CF-DSC**（CBOR + FastLZ）在各阶段的体积变化（使用本仓库 `go run` 实测）：

**示例 A（温度采集报文，164 B）**：
```json
{"age":2,"lineTemp_1":0,"lineTemp_2":0,"lineTemp_3":0,"lineTemp_4":0,"targetTemp":220,"temp_1":220,"temp_2":220,"temp_3":220,"temp_4":0,"temp_average":220,"type":2}
```

1. **D — 字典键替换（Dictionary Substitution）**：
   依据键映射表将长字符串键替换为短整数 ID（例如 `"type"→0`、`"lineTemp_3"→10`、`"lineTemp_1"→11`、`"temp_average"→18`、`"targetTemp"→19`）。
   - 如果某个键尚未收录进字典，**直接保留原字符串键**，递归遍历嵌套对象与数组（见 [`model/substitutiones/cbor_substitution/encode.go`](model/substitutiones/cbor_substitution/encode.go)）。
2. **S — Canonical CBOR 序列化（Serialization）**：
   采用 RFC 8949 Canonical CBOR 编码。CBOR 彻底消除了 JSON 的双引号、冒号、逗号与花括号开销；更关键的是，**ID 在 `0–23` 范围内的无符号整数键在 CBOR 中仅占 1 个字节**，而原键名 `"waterCurtainStartTemp"` 仅文本就占 23 字节（含引号）。同时，CBOR Map 原生允许 `uint64` 整数键与 `ByteString` 字符串键混排。
3. **C — 轻量无损压缩（Compression）**：
   对 CBOR 二进制流执行 FastLZ（或 Snappy / LZ4HC / Zstd 等）压缩，进一步消除重复数值与结构字节。

下表展示了两条真实单包与完整 346,252 条数据集在各阶段的实测字节数：

| 阶段 / 方法 | 示例 A：温度报文 (164 B) | 示例 B：风机报文 (80 B) | 全量 346,252 条均值 (76.80 B) | 全量空间节省率 |
|---|---:|---:|---:|---:|
| 原始紧凑 JSON | 164 B | 80 B | 76.80 B | 0.00% |
| 直接 FastLZ 压缩 JSON | 97 B (-40.9%) | 55 B (-31.2%) | 60.08 B | 21.77% |
| **CF-DSC 冷启动（0 号空字典）**：CBOR + FastLZ | 92 B (-43.9%) | 50 B (-37.5%) | 55.54 B | **27.68%** |
| **CF-DSC 完整字典（仅 D + S）**：键替换 + CBOR | 54 B (-67.1%) | 33 B (-58.8%) | 26.94 B | **64.92%** |
| **CF-DSC 完整字典（D + S + C）**：键替换 + CBOR + FastLZ | **53 B (-67.7%)** | **34 B (-57.5%)** | **27.61 B** | **64.05%** |

> **细节说明**：在 CBOR 已经将短报文压缩到约 27 B 后，极短包上的 FastLZ 帧控制字节会带来约 1 B 的轻微开销；但对于更长、含数组或重复字段的报文（如示例 A 及实际业务中含多组配置数组的报文），第 C 级压缩仍能进一步缩减体积。同时可以看到，**即便在 0 号空字典冷启动阶段（27.68%），CF-DSC 也已优于直接用 FastLZ（21.77%）或 Snappy（23.13%）压缩原始 JSON**。

### 2.2 字典编码策略：FLWS 频长加权评分与遗传算法寻优

在 CBOR 中，整数编码长度随数值增大呈阶梯增长：

| 整数 ID 范围 | CBOR 编码长度 | 分配策略 |
|---|---|---|
| `0 – 23` | **1 字节** | 优先分配给综合收益最高的 24 个键 |
| `24 – 255` | **2 字节** | 次高频 / 次长键 |
| `256 – 65535` | **3 字节** | 低频键 |

传统的 Huffman 思路只看出现频次，但忽略了不同 JSON 键名的字节长度差异（高频短键 `"id"` 与中频长键 `"waterCurtainStartTemp"` 的收益并不相同）。为此，DSC 在 [`dictionary/flws/`](dictionary/flws/) 中实现了 **FLWS（Frequency-Length Weighted Score，频长加权评分算法）**：

1. **Box-Cox 变换抑制频次长尾**（[`boxcox.go`](dictionary/flws/boxcox.go)）：物联网不同类型报文上报周期差异极大（注册报文几十条，遥测报文数十万条），直接线性归一化会被极值淹没。FLWS 通过 Nelder-Mead 优化器求解极大似然函数 $\mathcal{L}(\lambda)$ 得到最优 $\lambda$，对原始键频序列做 Box-Cox 幂变换 $T = \text{BoxCox}(\text{Count}, \lambda)$。
2. **双维度 Z-Score 标准化**（[`zscore.go`](dictionary/flws/zscore.go)）：分别对变换后的频次 $T$ 和键名长度 $L$ 做 Z-Score 标准化，得到无量纲分布 $X$ 与 $Y$。
3. **加权评分与稳定排序**（[`flws.go`](dictionary/flws/flws.go)）：引入权重参数 $w \in [0, 1]$ 计算每个键的综合得分：
   $$Z_i = w \cdot X_i + (1 - w) \cdot Y_i$$
   按 $Z_i$ 降序分配整数 ID `0, 1, 2, ...`（得分相同时依次按长度、频次及字典序稳定破平）。
4. **离线权重寻优**（[`dictionary/optimizer.go`](dictionary/optimizer.go)）：提供基于 `eaopt` 遗传算法的离线训练工具 `TrainWithFile`，以真实数据集上的整体压缩率为适应度函数，自动搜索最优权重 $w^*$（并与 $w=1.0$ 对比取优）。

---

## 三、云边动态字典协同与传输协议

仅有离线压缩算法还不足以落地生产。本仓库的另一核心部分是围绕 DSC 构建的**云边动态字典协同中间件**（`encoder-lua/` + `decoder-go/`），让字典从「离线运维负担」变成「协议自动管理的轻量状态」。

![DSC 云边动态字典闭环架构](docs/figures/architecture-zh.svg)

### 3.1 动态字典的四步闭环生命周期

1. **0 号空字典冷启动**
   - 云端初始化 8 槽字典组 `TableGroup`（[`decoder-go/dsc/dictionary/core/dictable.go`](decoder-go/dsc/dictionary/core/dictable.go)），其中 **0 号槽位永久保留为空表**（`checkSum = ""`，非循环占用）。
   - 边缘端 `TransportDSC` 启动时默认 `self.dict = {}`、`dict_version = 0`、`dict_checksum = ""`（[`encoder-lua/transport.dsc.lua`](encoder-lua/transport.dsc.lua)）。设备开机无需任何离线配置即可发送压缩帧。
2. **局部命中与新字段无损混排**
   - 编码端逐键查表 `newkey = dict[key] or key`：命中则替换为整数 ID，未命中则原样保留字符串。
   - 云端解压并反序列化 CBOR 后，由 [`SeparateKey`](decoder-go/dsc/utils/separateKeyForMap.go) 自动将映射表中的键分离为 `intKeys []int64`（已编码键）与 `stringKeys []string`（未编码新键）。已编码键查对应版本字典还原，未编码键直接保留，**业务新增字段不会因为字典滞后而丢弃或报错**。
3. **在线键频统计与定向自愈下发**
   - 每次解码时，云端 [`GetDictionary`](decoder-go/dsc/dictionary/dictManager.go) 同时完成两件事：将本帧所有键（含已编码与新键）计入全局频次表 `CountTable.BatchUpdate`，并将新发现的 `stringKeys` 增量追加到当前最新版本字典中（`dictGroup.Push`）。
   - 当 [`dsc.Parse`](decoder-go/dsc/service.go) 检测到**帧中存在未编码键（`len(UnCodeKeys) > 0`）**、**帧头版本号无效**或**解压异常**时，自动调用 `DistributeDictionary`，通过 MQTT 主题 `/dsc/d/<clientId>` **仅向该设备**精准下发最新字典 JSON：
     ```json
     {
       "version": 1,
       "checksum": "67a4c210",
       "dict": { "type": 0, "temp_1": 1, "fan_1": 2 }
     }
     ```
   - 边缘端收到后比对 `version` 与 `checksum`：版本或校验码变化则清空本地旧表执行全量替换，否则直接合并为增量更新。
4. **8 槽版本环平滑滚动升级**
   - 运维侧或定时任务可调用 `PUT /dict/update/:w` 触发 FLWS 按权重 $w$ 重排当前 `CountTable` 生成新一代最优字典，并自动切换至环形下一槽位 `nextVersion = (current + 1) % 8`（跳过保留槽 0，即在 **1–7 号槽位循环轮换**），同时以当前 Unix 十六进制时间戳作为新版本 `checkSum`。
   - 由于历史槽位字典保留在内存中，云端解析帧时**严格按照帧头自带的版本号回查对应历史槽位与 `checkSum`**——尚未升级的旧设备、网络中滞留的在途旧帧都能无缝解码，实现零停机灰度演进。

### 3.2 传输帧二进制格式（Wire Protocol）

边缘端 [`encoder-lua/frame.dsc.lua`](encoder-lua/frame.dsc.lua) 与云端 [`decoder-go/dsc/frame/frame.go`](decoder-go/dsc/frame/frame.go) 共同实现了极简的变长二进制帧格式（最小仅 **1 字节帧头**）：

```text
 0   1   2   3   4   5   6   7
+---+---+---+---+---+---+---+---+
|  Ver (3b) |   LenCode (5b)    |  Byte 0: 帧头（版本号 0–7 + 变长长度码）
+---+---+---+---+---+---+---+---+
|   Extended Length (0/1/2/4B)  |  仅当 LenCode ∈ {24, 25, 26} 时存在（大端序）
+-------------------------------+
|                               |
|   XOR-Obfuscated Payload      |  压缩字节流 ⊕ SHA-256(checkSum) 循环异或
|                               |
+-------------------------------+
```

- **版本号（高 3 bit）**：取值 `0–7`，直接索引云端 `TableGroup[version]`，其中 `0` 为冷启动空字典槽位。
- **变长长度编码（低 5 bit，借鉴 CBOR 整数编码）**：
  - `0–23`：载荷长度直接等于该 5 bit 值（帧头总长仅 **1 字节**）；
  - `24`：后续 1 字节为 `uint8` 长度（支持 ≤ 255 B）；
  - `25`：后续 2 字节大端 `uint16` 长度（支持 ≤ 65,535 B）；
  - `26`：后续 4 字节大端 `uint32` 长度（支持 ≤ 4 GiB）。
- **版本绑定异或混淆**：使用该版本字典 `checkSum` 的 `SHA-256` 摘要（32 字节）对压缩载荷做循环按位异或。一方面提供基础传输混淆，另一方面隐式校验云边字典版本一致性——若 `checkSum` 不匹配，解压阶段立即失败并自动触发字典重推自愈。

### 3.3 云端 REST API 与 MQTT 主题约定

云端中间件（`decoder-go/`，Gin 框架，默认监听 `config.yaml` 中 `system.addr`，示例为 `11175`）提供以下接口：

| 接口 / 主题 | 方向 | 作用 |
|---|---|---|
| `POST /emqx/report` | EMQX Webhook → 云端 | 接收设备上行的二进制压缩帧，解析还原标准 JSON 后通过 HTTP 转发或 MQTT 重发布 |
| `GET /dict/key` | 运维 / 监控 → 云端 | 查询当前生效字典的版本号、`checksum` 及完整键映射表 |
| `GET /dict/count` | 运维 / 监控 → 云端 | 查询 `CountTable` 全局键频统计结果 |
| `PUT /dict/update/:w` | 运维 / 定时任务 → 云端 | 以 FLWS 权重 `w ∈ [0, 1]` 重新导出字典并切换至下一版本槽位 |
| `/dsc/p/<device_id>` | 边缘设备 → Broker | 推荐上行压缩主题（开启 `dmc.mqttRepublish: true` 时云端剥离 `/dsc/p/` 前缀后重发布明文 JSON） |
| `/dsc/d/<client_id>` | 云端 → 边缘设备 | 字典精准下发主题，`TransportDSC:auth(client_id)` 自动订阅 |

---

## 四、框架架构与二次开发

### 4.1 可插拔核心接口与 11 个内置实例

算法核心定义在 [`model/dsc_model.go`](model/dsc_model.go)，由三个接口组合构成：

```go
type DictSubstitutionMethod interface {
    Encode(data map[string]interface{}, dict map[string]int) map[interface{}]interface{}
    Decode(data map[interface{}]interface{}, dict map[string]int) map[string]interface{}
}

type SerializationMethod interface {
    Encode(data map[interface{}]interface{}) ([]byte, error)
    Decode(data []byte) (map[interface{}]interface{}, error)
}

type CompressionMethod interface {
    Compress(data []byte) ([]byte, error)
    Decompress(data []byte) ([]byte, error)
}
```

仓库在 `instance/` 下内置 **11 个完整实现并附带单元测试的压缩实例**：

| 实例 | 管线组合（D + S + C） | 目录 | 定位与特点 |
|---|---|---|---|
| **CF-DSC** ⭐ | Key 替换 + CBOR + FastLZ | `instance/cbor_fastlz_dsc` | **默认推荐**：免维护统计字典，超短报文高压缩比，云边同步极轻 |
| **CS-DSC** | Key 替换 + CBOR + Snappy | `instance/cbor_snappy_dsc` | 低延迟优先，压缩率接近 CF-DSC |
| **CZ-DSC** | Key 替换 + CBOR + Zstd | `instance/cbor_zstd_dsc` | 扩展实例：配合本域 Zstd 统计字典可在长报文场景冲击更高压缩率 |
| **CLH-DSC** | Key 替换 + CBOR + LZ4HC | `instance/cbor_lz4hc_dsc` | 较高压缩率，适合离线/算力充裕场景 |
| **CM-DSC / CL-DSC** | Key 替换 + CBOR + zlib / LZ4 | `instance/cbor_miniz_dsc`, `cbor_lz4_dsc` | 论文原始对照实例 |
| **MF / MS / MLH / MM / ML-DSC** | Key 替换 + MessagePack + 对应压缩器 | `instance/msgpack_*_dsc` | 验证序列化层可无缝替换为 MessagePack |

### 4.2 Go 代码集成示例

```go
package main

import (
    "fmt"
    "dscModel/dictionary"
    cfdsc "dscModel/instance/cbor_fastlz_dsc"
    czdsc "dscModel/instance/cbor_zstd_dsc"
)

func main() {
    msg := `{"type":2,"age":2,"targetTemp":220,"temp_1":220,"temp_2":220,"temp_average":220}`

    // 1. 构建键字典（实际生产由云端在线统计，离线也可从历史样本生成）
    dict, _ := dictionary.GetDictionaryWithFile("data/sample_1k.jsonl", 1.0)

    // 2. 使用旗舰 CF-DSC 压缩与解压（也可传入空 map[string]int{} 体验冷启动）
    compressed, err := cfdsc.Compress(msg, dict)
    if err != nil {
        panic(err)
    }
    restored, err := cfdsc.Decompress(compressed, dict)
    if err != nil {
        panic(err)
    }
    fmt.Printf("CF-DSC: %d B -> %d B, restored=%s\n", len(msg), len(compressed), restored)

    // 3. 使用扩展 CZ-DSC（zdict 传 nil 即为无 Zstd 字典模式，传入 []byte 即启用统计字典）
    codec, _ := czdsc.New(dict, nil)
    defer codec.Close()
    zCompressed, _ := codec.Compress(msg)
    zRestored, _ := codec.Decompress(zCompressed)
    fmt.Printf("CZ-DSC: %d B -> %d B, restored=%s\n", len(msg), len(zCompressed), zRestored)
}
```

如需构建自定义组合，只需实现上述三个接口中的任意一级，调用 `model.NewDSCMethod(myD, myS, myC)` 即可。

### 4.3 LuatOS 边缘端接入示例（`encoder-lua/`）

`TransportDSC` 封装了 LuatOS 原生 `mqtt` 客户端，业务代码只需替换创建方式，压缩、帧封装、版本管理与 `/dsc/d/<client_id>` 字典接收均自动透明完成（完整示例见 [`encoder-lua/main.lua`](encoder-lua/main.lua)）：

```lua
local transportDSC = require("transport.dsc")

local client = transportDSC.create(nil, "your-broker-host", 1883)
client:auth("D_" .. mcu.unique_id():toHex())  -- 自动订阅 /dsc/d/<client_id>
client:connect()

-- 直接发布原始 JSON 字符串：内部自动完成 键替换 -> CBOR -> FastLZ -> DSC 帧封装
client:publish("/dsc/p/device01", '{"type":6,"fan_1":1,"fan_2":0}')
```

> `encoder-lua/` 依赖 LuatOS 固件内置全局模块（`json`、`fastlz`、`crypto`、`log`、`mqtt`、`sys`），面向合宙等 4G Cat.1 模组；桌面环境验证请使用 Go 模块与 `harness`。

---

## 五、快速上手

### 环境要求

- **Go >= 1.22**（云端中间件 `decoder-go/go.mod` 声明 `go 1.23.3`，推荐使用 Go 1.23+）
- **Python >= 3.10** + `pip install zstandard`（仅在生成 50/500 MB 大规模合成集或运行批量基准脚本时需要；纯 Go 编译、单测与自带数据复现不依赖 Python）

### 1. 运行全部单元测试

```bash
# 根模块：11 个算法实例、FLWS、序列化与压缩原语
go test ./...

# 云端中间件模块（无需启动外部 MQTT / EMQX Broker）
cd decoder-go
cp config.example.yaml config.yaml      # Windows: copy config.example.yaml config.yaml
go build ./...
go test ./...
cd ..
```

### 2. 编译基准工具并复现论文脱敏全量集

仓库随附完整脱敏论文数据集 `data/paper_dataset_346k_desensitized.jsonl.gz`（346,252 条，gzip 后仅 **134 KB**）和 1,000 条冒烟样本 `data/sample_1k.jsonl`。

```bash
# 编译逐行基准测试工具
go build -o harness/harness ./harness   # Windows: -o harness/harness.exe

# 1,000 条快速冒烟测试
./harness/harness -ds data/sample_1k.jsonl -method cf_dsc

# 346,252 条论文全量脱敏集复现（CF-DSC 与修正后的复用 Zstd）
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method cf_dsc
./harness/harness -ds data/paper_dataset_346k_desensitized.jsonl.gz -method zstd_fixed -dict data/dictionary_max.dict
```

典型输出（耗时随硬件浮动，`SpaSaving` 与 `Ratio` 为确定性结果）：

```text
DATASET rows=346252 totalBytes=26591109 totalMiB=25.36 avg=76.80 min=41 max=165
DICT_SOURCE train=<same as ds>
DICT    entries=33
RESULT  cf_dsc  n=346252 SpaSaving=64.05% Time=5.29s Ratio=2.78 AvgTPS=4.79MB/s TRR=1.72 verified=true
```

`harness` 支持的常用参数：`-ds`（输入 `.jsonl`/`.jsonl.gz`）、`-trainds`（独立指定字典训练集，默认与 `-ds` 相同）、`-method`（支持全部 11 个 DSC 实例及 `lz4`/`lz4hc`/`snappy`/`fastlz`/`miniz`/`zstd_fixed`/`zstd_fixed_nodict`/`zstd_orig`/`none` 共 21 种方法）、`-dict` / `-zdict`（Zstd 字典路径）、`-limit`（仅测前 N 条）、`-raw`（直接按原始行压缩，不重序列化）。

### 3. 复现多行业大规模基准与 CZ-DSC 留出集实验

大体积数据集（50–500 MB）不提交至 Git，由脚本按固定随机种子本地生成：

```bash
pip install zstandard

# 生成论文域 50 MB 与行业合成集（支持 smart_meter / vehicle / env / plc / wearable / smart_home）
python scripts/gen_datasets.py --profile paper --target-mb 50 \
    --base data/paper_dataset_346k_desensitized.jsonl.gz \
    --out data/benchmark/paper_50m.jsonl.gz
python scripts/gen_datasets.py --profile smart_meter --target-mb 50 \
    --out data/benchmark/smart_meter_50m.jsonl.gz

# 从仓库自带的 MIT 真实公开快照生成 50 MB 放大集（离线可用）
python scripts/import_github_datasets.py --target-mb 50

# 批跑 7 方法矩阵（自动为各行业训练 8 KB 同域 Zstd 字典，输出至 results/）
python scripts/run_benchmarks.py --workers 6

# 运行 CZ-DSC 80/20 严格训练/测试分离实验与跨域对照
go build -o tools/czsamples/czsamples ./tools/czsamples
python scripts/cz_dsc_experiment.py
python scripts/cz_dsc_cross.py
```

### 4. 启动云端中间件对接 EMQX / MQTT

```bash
cd decoder-go
cp config.example.yaml config.yaml   # 修改 mqtt.host / port 及 system.addr
go run .
```

配置说明：
1. 默认读取当前目录 `config.yaml`，也可通过环境变量 `DSC_CONFIG=/path/to/config.yaml` 指定路径。
2. 在 EMQX 中配置规则引擎，将设备上行压缩主题（建议 `/dsc/p/<device_id>`）转发至 Webhook `http://<host>:<addr>/emqx/report`。
3. 开启 `dmc.mqttRepublish: true` 后，中间件会自动将解码后的标准 JSON 去掉 `/dsc/p/` 前缀重新发布至原业务主题。

---

## 六、实测基准与工程选型

> **统一测试口径**：所有基准均以 JSON Lines（每行一个独立 JSON 对象）格式读取，按论文口径重序列化为紧凑 JSON 后**逐条压缩、逐条解压，并逐条执行 `eqJSON` 语义一致性校验（`verified=true`）**，不做整文件批量压缩。

### 6.1 论文脱敏全量集（346,252 条，总计 25.36 MiB，均值 76.80 B）

| 压缩器 | 空间节省率 SpaSaving | 压缩比 Ratio | 参考耗时 (s)* | 字典同步需求 |
|---|---:|---:|---:|---|
| **CF-DSC**（CBOR + FastLZ + Key 表） | **64.05%** | **2.78** | 5.05 | 仅轻量 Key 映射表（支持空表冷启动） |
| CLH-DSC（CBOR + LZ4HC + Key 表） | 62.75% | 2.68 | 18.60 | 仅轻量 Key 映射表 |
| CS-DSC（CBOR + Snappy + Key 表） | 62.31% | 2.65 | 4.74 | 仅轻量 Key 映射表 |
| CM-DSC（CBOR + zlib + Key 表） | 49.99% | 2.00 | 37.74 | 仅轻量 Key 映射表 |
| CL-DSC（CBOR + LZ4 + Key 表） | 40.18% | 1.67 | 118.20 | 仅轻量 Key 映射表 |
| Zstd（论文原 7 KB 字典，复用 Codec） | 33.36% | 1.50 | 3.78 | 8 KB 字节级统计字典，双端逐字节一致 |
| LZ4HC（裸块压缩 JSON） | 23.56% | 1.31 | 12.78 | 无 |
| Snappy（直接压缩 JSON） | 23.13% | 1.30 | 0.11 | 无 |
| FastLZ（直接压缩 JSON） | 21.77% | 1.28 | 0.68 | 无 |
| zlib（源码包名 `miniz`，底层为 `compress/zlib`） | 20.48% | 1.26 | 29.46 | 无 |
| LZ4（分帧 Writer 压缩 JSON） | -4.63% | 0.96 | 106.38 | 无 |

*\* 参考耗时为同机单线程往返（压缩 + 解压）时间；Zstd 为修正每包重建 bug 后采用复用 `Codec` 的实测值（原论文写法与修正细节见 [`docs/zstd-fix.md`](docs/zstd-fix.md)）。此外，在 80/20 留出集（69,251 条未见样本）及全新重采样合成集上，CF-DSC 分别取得 **64.05%** 与 **64.36%**，验证了键名替换字典在固定 Schema 下的无衰减泛化能力（见 [`results/holdout_and_synthetic.md`](results/holdout_and_synthetic.md)）。*

> **关于 Zstd 字典质量的补充实验**：上表 33.36% 对应论文随附的 7,108 B 字典 `data/dictionary_max.dict`。若在同一论文域训练集上使用 `zstandard` 重新训练一份 8 KB JSON 字典，纯 JSON + Zstd 在留出集可达 **64.94%**、全量集可达 **66.18%（Ratio 2.96）**。这表明充分调优后的 Zstd 在压缩率上限上可与 CF-DSC 持平甚至略优，二者的核心差异在于**字典训练与运维同步成本**。

### 6.2 跨行业 19 数据集基准摘要

完整 19 数据集 × 7 方法共 133 组实测记录保存在 [`results/benchmark_matrix.md`](results/benchmark_matrix.md) 与 [`results/benchmark_matrix.json`](results/benchmark_matrix.json)。下表摘录代表性行业对比（`Zstd` 列均采用本域训练的 8 KB 字典，论文域沿用 `dictionary_max.dict`）：

| 数据集 | 场景特征 | 行数 | 平均长度 | CF-DSC | CS-DSC | Zstd (8 KB dict) | FastLZ |
|---|---|---:|---:|---:|---:|---:|---:|
| `paper_346k_desensitized` | 肉鸭棚 4G DTU 真实报文 | 346,252 | 76.80 B | **64.05% / 2.78** | 62.31% / 2.65 | 33.36% / 1.50 | 21.77% / 1.28 |
| `paper_500m` | 论文域 500 MB 规模测试 | 6,476,095 | 77.21 B | **64.23% / 2.80** | 62.51% / 2.67 | 30.15% / 1.43 | 19.78% / 1.25 |
| `github_smartlight_raw` | 智慧路灯真实公开遥测（MIT） | 3,836 | 167.59 B | **66.82% / 3.01** | 66.23% / 2.96 | 55.06% / 2.23 | 7.45% / 1.08 |
| `ett_h1_50m` | 电力变压器温度时序（ETDataset） | 208,063 | 239.15 B | **62.75% / 2.68** | 62.40% / 2.66 | 58.01% / 2.38 | 6.59% / 1.07 |
| `wearable_50m` | 可穿戴健康监测（合成） | 306,715 | 162.57 B | **46.24% / 1.86** | 45.13% / 1.82 | 44.36% / 1.80 | 1.17% / 1.01 |
| `smoke_real_raw` | 烟雾传感器公开集（DataCastle） | 62,630 | 258.04 B | 51.76% / 2.07 | 51.11% / 2.05 | **55.03% / 2.22** | 6.00% / 1.06 |
| `smart_meter_50m` | 智能电表长报文（合成） | 250,817 | 198.21 B | 35.81% / 1.56 | 35.10% / 1.54 | **49.41% / 1.98** | 3.27% / 1.03 |
| `github_ev_raw` | 电动车型复杂嵌套 JSON（MIT） | 293 | 601.96 B | 59.02% / 2.44 | 59.05% / 2.44 | **66.17% / 2.96** | 19.92% / 1.25 |

**规律总结**：在全部 19 个数据集对比同域 8 KB 字典 Zstd 时，CF-DSC 取得 **10 胜 9 负**（平均高出 7.04 个百分点）。当报文**短小、键名占比高、结构稳定**（如 DTU、路灯、变压器时序）时，键替换 + CBOR 优势显著；当报文变长（200–600 B）且**数值/长字符串值冗余占主导**（如智能电表、车型配置 JSON）时，字节级统计字典能捕获更多值域重复，优势更明显。

### 6.3 CZ-DSC 实验：Zstd 字典输入域与同/异赛道对比

为验证在 DSC 框架内将后端替换为 Zstd（即 **CZ-DSC** = Key 替换 + CBOR + Zstd）的实际效果，我们将论文脱敏集按行严格切分为 **训练集 277,001 条（80%）/ 留出测试集 69,251 条（20%）**，所有键映射表与 8 KB Zstd 字典均仅在训练集构建（完整数据见 [`results/cz_dsc_experiment.json`](results/cz_dsc_experiment.json)）：

| 方法（69,251 条未见留出测试集） | Zstd 字典训练输入域 | SpaSaving | Ratio | 往返耗时 (s) |
|---|---|---:|---:|---:|
| **CF-DSC**（CBOR + FastLZ） | 无需统计字典 | **64.06%** | **2.78** | 1.08 |
| CZ-DSC（无 Zstd 字典） | 无 | 48.04% | 1.92 | 1.00 |
| CZ-DSC（错域字典：JSON 文本） | 紧凑 JSON 文本 | 42.84% | 1.75 | 1.34 |
| CZ-DSC（错域字典：纯 CBOR） | 纯 CBOR 字节 | 42.84% | 1.75 | 1.39 |
| CZ-DSC（正确域字典：DSC + CBOR） | **键替换 + CBOR 字节** | **64.18%** | **2.79** | 1.29 |
| JSON + Zstd（同域 8 KB 字典） | 紧凑 JSON 文本 | 64.94% | 2.85 | 0.42 |

结合 5 个跨行业数据集的公平切分测试（`scripts/cz_dsc_cross.py`），得到三项关键工程结论：

1. **Zstd 字典必须训练在压缩器实际接收的字节域上**：CZ-DSC 后端输入是经过键替换与 CBOR 编码后的二进制流；将字典错误地训在 JSON 文本或纯 CBOR 上会导致压缩率跌至 42.84%，**甚至劣于不带字典的 48.04%**（匹配失效叠加帧头字典 ID 开销）。
2. **不维护 Zstd 统计字典时，CF-DSC 全线领先**：在论文留出集（64.06% vs 48.04%，+16.02 pp）及 5 个跨行业集（+1.40～+7.36 pp）上，CF-DSC 全部优于无字典 CZ-DSC。
3. **允许逐域维护 8 KB Zstd 字典时，CZ-DSC 在长报文域大幅提升**：在电表、路灯、ETT、EV、烟雾 5 个跨域集上，带本域字典的 CZ-DSC 可超过 CF-DSC **8.26～28.11 个百分点**；而在论文 76.8 B 超短报文域仅高出 **+0.12 个百分点**（64.18% vs 64.06%）且耗时略高。

### 6.4 工程选型指南

| 选型方案 | 适用场景 | 核心权衡 |
|---|---|---|
| **CF-DSC** ⭐ | 4G Cat.1 / DTU 超短报文、海量异构终端、字段频繁迭代、希望零运维冷启动 | 仅同步轻量键表，支持空表起步与版本环回查，省去统计字典的离线训练与同步成本 |
| **CS-DSC** | 与 CF-DSC 类似，但边缘端/服务端对编解码延迟更敏感 | 压缩率略低 0.5–1.7 pp，换取更低 CPU 开销 |
| **CZ-DSC（配本域字典）** | 报文较长（>150 B）、字段分布稳定、具备按业务域离线训练与推送 8 KB 字典能力 | 压缩上限最高（结合键替换与值域统计），但需双端字节级字典强一致 |
| **JSON + Zstd（配本域字典）** | 服务端/网关之间高速传输、追求极致吞吐且不介意离线字典管理 | 吞吐最快、无需 JSON 解析与 CBOR 编解码，同样需要按域离线维护统计字典 |

---

## 七、目录结构、数据脱敏与勘误

### 仓库目录

```text
.
├── model/                 DSC 核心抽象（D / S / C 接口定义）及 CBOR、MessagePack、FastLZ、Snappy、LZ4、zlib 实现
├── instance/              11 个可插拔压缩实例（含 cbor_fastlz_dsc / cbor_snappy_dsc / cbor_zstd_dsc 等）
├── dictionary/            离线键频统计、FLWS（Box-Cox + Z-Score）打分导出与遗传算法（eaopt）权重寻优
├── decoder-go/            云端中间件独立模块（Gin API、TableGroup 8 槽字典引擎、帧解析、MQTT 精准推送与重发布）
├── encoder-lua/           边缘端 LuatOS Lua 编码器（cf.dsc.lua、frame.dsc.lua、transport.dsc.lua、main.lua）
├── benchmark/             性能指标统计与 Zstd 包装（含修正后的复用 Codec）
├── harness/               逐行 JSONL 基准测试主程序（支持 21 种方法与逐条语义往返校验）
├── tools/czsamples/       导出 JSON / 纯 CBOR / DSC+CBOR 三类 Zstd 字典训练样本的工具
├── scripts/               保格式脱敏、合成与跨行业数据生成、GitHub 数据导入、矩阵及 CZ-DSC 实验脚本
├── data/                  随附小体积核心数据（346k 脱敏论文集、sample_1k、MIT 公开快照及 Zstd 字典）
├── results/               133 组跨行业基准矩阵、CZ-DSC 留出集结果、全量复现与泛化检验记录
├── docs/                  架构图、Zstd 修正详解（zstd-fix.md）及交互式介绍页（index.html）
├── DATA_SOURCES.md        全部数据集出处、转换方式与许可声明
├── ERRATA.md              已发表论文的勘误与实现修正说明
└── CITATION.cff / LICENSE / NOTICE
```

### 数据隐私与脱敏

原始肉鸭棚数据集中的唯一设备标识字段 `iccid` 已通过 [`scripts/desensitize.py`](scripts/desensitize.py) 执行**保格式确定性双射脱敏**（随机种子 + HMAC-SHA256 驱动 6 轮 Feistel 网络）：保留 8 位号段前缀、长度、字符集分布与重复关联关系，不同真实值绝不碰撞，脱敏后所有压缩指标与原数据完全一致（报告见 [`data/desensitization_report.json`](data/desensitization_report.json)，不含原始值与盐值）。仓库不含任何真实设备号、业务数据库转储、EMQX 备份或真实服务器凭据。

第三方公开数据集（DataCastle 烟雾检测、GitHub `Gabs313` 智慧路灯、`chargeprice/open-ev-data` 及 `zhouhaoyi/ETDataset`）的来源与再分发合规说明详见 [`DATA_SOURCES.md`](DATA_SOURCES.md) 与 [`NOTICE`](NOTICE)。

### 论文勘误

已发表论文中存在 Zstd 基线未复用编码器导致耗时偏高、原始文本与规范化输入统计口径差异以及个别引用编号笔误等问题。相关根因、代码级修复与修正前后对照均已完整记录在 [`ERRATA.md`](ERRATA.md) 和 [`docs/zstd-fix.md`](docs/zstd-fix.md) 中，本仓库基准默认采用修正后的复用 Codec（`zstd_fixed`），同时保留 `zstd_orig` 以便复现对照。

---

## 八、开源协议与引用

- **源代码**：采用 [MIT License](LICENSE) 许可，允许商用、修改、分发及闭源集成。
- **脱敏论文数据集与合成数据集**：采用 [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) 许可；第三方公开数据遵循各自原许可（见 [`DATA_SOURCES.md`](DATA_SOURCES.md)）。

如果本项目或数据集对你的研究或工程有所帮助，欢迎引用：

```bibtex
@inproceedings{wang2025dsc,
  title     = {DSC: A Compression Algorithm for JSON Communication Data in IoT},
  author    = {Wang, Sen and Zhu, Kongwei},
  booktitle = {2025 4th International Conference on Electronic Information Engineering, Big Data and Computer Technology (EIBDCT)},
  year      = {2025},
  publisher = {IET Conference Proceedings},
  doi       = {10.1049/icp.2025.2750}
}
```
