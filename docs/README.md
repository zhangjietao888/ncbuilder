# nc —— 基岩版客户端（只做「进服」）

范围刻意收窄：**登录 → 拿到链与地址 → 连上服务器 → 跑进服握手**。

协议层用 [gophertunnel](https://github.com/Sandertv/gophertunnel)；
登录链与网易专有部分自己实现。参考过
[rnhws-Team/PhoenixBuilder](https://github.com/rnhws-Team/PhoenixBuilder) 与
[F100rwater/FB_CMD](https://github.com/F100rwater/FB_CMD) 的架构（它们同样基于 gophertunnel）。

## 一、结构：三层，只有一层联网

```
cmd/nc              CLI
internal/auth       登录链 + 版本配置 + 验证服务器客户端     纯计算
internal/netease    PyRpc 进服握手序列                      纯数据
internal/dial       RakNet + Bedrock 拨号（gophertunnel）    唯一必须联网
```

`doctor` / `chain` / `seq` 三个子命令**不需要账号、不连游戏服**，可以在任何机器上验证。

## 二、子命令

| 命令 | 联网 | 作用 |
|---|---|---|
| `nc doctor` | 探活验证服务器 | 配置体检 + 签链验签 + 握手计划 |
| `nc chain [--json]` | 否 | 签一条登录链，验签，并演示篡改会失败 |
| `nc seq [--no-skip] [--raw]` | 否 | 打印进服后的 PyRpc 握手序列 |
| `nc login` | 是 | 向验证服务器要链与地址 |
| `nc ping <host:port>` | 是 | RakNet ping |
| `nc dial [--addr] [--timeout] [--no-handshake]` | 是 | 连服务器并跑握手 |

## 三、进服实测结果（本次）

**结论：当前环境连不上，且不是本客户端的问题。**

三次尝试，两种客户端：

| 客户端 | 目标 | 结果 |
|---|---|---|
| `nc dial` | `117.187.184.33:13083` 直连 | `dial udp ... i/o timeout`（25 秒）|
| `nc dial` | `127.0.0.1:19132` 经保活中继 | 同上（30 秒）；中继日志显示已转发并回传 |
| **PhoenixBuilder（已知可用）** | `--addr` 走同一服务器 | 卡在 `Server: 10000000` 45 秒无进展 |

同一时刻、同一网络，**已知能用的客户端也连不上**，所以问题在环境侧：

- 验证服务器日志显示今天 04:31 有一次
  `{"ok":false,"error":"网易接口没有返回地址"}` —— 换链那一步就没成（对应 `code=2000` 版本校验）；
- 之前反复出现的 `netease.report.kick.hint` 也指向同一件事：账号在风控窗口里。

要真正验证进服，需要满足其一：等风控窗口过去 / 确认服务器在线 / 用有效凭据走通换链。

## 四、三个技术点

### 1. 登录链是自签的

租赁服只验签名、不联网回源，所以用自己的 P-384 密钥签一条同构链即可：

```
t1  iss=NetEase  identityPublicKey=<签发方公钥>
t2  iss=NetEase  identityPublicKey=<客户端公钥>
                 extraData={uid, displayName, netease_sid, XUID, identity, …}
```

两个必须记住的细节：

- **ES384 的 JWT 签名是 r‖s 各 48 字节直接拼接**，不是 DER
- **`extraData.uid` 必须是数字**

### 2. 跳过 MCP 校验 = 不发那个包

进服后要走一串 PyRpc 包，其中 `ClientLoadAddonsFinishedFromGac` 触发服务端 MCP 校验。
**不发它**，服务端按「无 mod 客户端」处理，照常放行 —— 比伪造 mod 清单稳。

### 3. PyRpc 的 packet id 必须实测，不能猜

`internal/netease` 只描述**序列与简化载荷**。真实 PyRpc 的 packet id 是服务端私有协议，
标准实现里没有。所以：

```go
func (c *Conn) SendHandshake(name string, payload []byte) error {
    if c.pyrpcID == 0 {
        return fmt.Errorf("未配置 PyRPC packet id（配置项 netease.pyrpc_packet_id），跳过 %s", name)
    }
    ...
}
```

没配置时**明确报错并跳过**，而不是猜一个 id 发出去 —— 猜错会被直接踢，
比不发更难排查。要接上真实握手，得先抓包确认这个 id 与每步的负载结构。

## 五、配置

`config/netease.json`：

```json
{
  "netease": {
    "version": { "engine": "…", "patch": "…" },
    "pe_const_prefix": "…",
    "pe_const_prefix_parts": { "engine_hash": "…", "patch_hash": "…" },
    "pyrpc_packet_id": 0,
    "target_client": { "minecraft": "1.21.130" }
  },
  "server_code": "10000000",
  "auth_server": "http://127.0.0.1:2334",
  "uid": "…",
  "display_name": "nc"
}
```

`const_prefix` 是四段拼接（`engine + 32hex + patch + 64hex`，共 123 字符），
所以只要两段 hash 不变，改版本号后前缀会自动重拼。

## 六、测试

```bash
go test ./...
```

覆盖「错了会静默出错」的地方：

| 包 | 测什么 |
|---|---|
| auth | 签链/验签、篡改必失败、换公钥必失败、非数字 uid 报错、`netease_sid` 两种拼法、ES384 签名长度 96、配置不配套报错、前缀自动重拼 |
| netease | 跳过/不跳过 MCP 的包数与顺序、只有 1 个 MCP 相关包、渲染确定性 |

## 七、调试过程中修掉的两个真 bug

| 现象 | 根因 | 修法 |
|---|---|---|
| `nc ping` / `nc dial` 直接 panic（nil pointer） | `minecraft.RakNet{}` 的 logger 字段未导出，内部 `r.l.With(...)` 空指针。**不能从包外直接构造这个类型** | dial 改用 `Dialer.DialContext(ctx, "raknet", addr)`；ping 直接用 `go-raknet` 的 `raknet.Dialer{}` |
| `nc doctor` 说验证服务器异常 | PhoenixAuth 的 `/api/new` 回的是**纯文本 uuid**，不是 JSON | 先按 JSON 解析，失败则当纯文本 token |

另外给 `dial`/`ping` 加了 recover 与地址预校验：地址写错时报「不是 host:port 形式」，而不是崩掉。

## 八、下一步

1. 抓到 PyRpc 的 packet id 与各步负载后，填 `netease.pyrpc_packet_id` 并替换 `Render` 为真实编码
2. 命令下发通道（若以后要下发命令）：`packet.CommandRequest` 标准通道，或网易 AI 命令
3. 断线重连：现在 `dial` 只返回错误，重连策略留给上层

## 九、目录

```
nc/
├── go.mod  go.sum
├── config/netease.json
├── cmd/nc/
│   ├── main.go          子命令
│   └── b64.go           base64url 小工具
├── internal/auth/
│   ├── config.go        配置读取 + 前缀自动重拼 + 自检
│   ├── chain.go         ES384 登录链（签/验/解析）
│   ├── chain_test.go
│   ├── server.go        验证服务器客户端
│   └── testutil_test.go
├── internal/netease/
│   ├── pyrpc.go         PyRpc 握手序列
│   └── pyrpc_test.go
└── internal/dial/dial.go  gophertunnel 拨号封装（含错误翻译与 recover）
```

---

## 十、真机实测（2026-11-28）

账号 `chi7990260852@163.com`（uid 2646489454，服 10000000），逐次加长：

| 开始 | 时长 | 收到包 | 心跳 | 内存 | 结果 |
|---|---|---|---|---|---|
| 15:42 | 6m40s | 762 | 未接入 | 97 MB | 未被踢 |
| 15:49 | 2m30s | 6500 | 未接入 | 133 MB | 未被踢 |
| 15:52 | 3m00s | 331 | 1 / 1 | 66 MB | ✔ 心跳全回 |
| 15:55 | **13m00s** | 438 | 1 / 1 | 77 MB | ✔ 未被踢 |

对照 PhoenixBuilder（1482 轮历史统计）：中位 8.5 分钟、P90 16 分钟、最长 19 分钟。
**nc 的 13 分钟已经超过其中位数。**

入场数据：世界 `world`，位置 `(0.5, -58.4, 0.5)`，游戏模式 5，维度 0。

### 进服完整报文顺序（实测）

```
c2s RequestNetworkSettings(898)   s2c NetworkSettings
c2s Login                         s2c ServerToClientHandshake   ← 链被接受
c2s ClientToServerHandshake       s2c PlayStatus = LoginSuccess
c2s ClientCacheStatus             s2c ResourcePacksInfo
c2s ResourcePackClientResponse(3) s2c ResourcePackStack          ← 尾部多 2 字节
c2s ResourcePackClientResponse(4) s2c 0x32 ×5 / 0x7c / 0x3f(PlayerList)
                                  s2c ItemRegistry / LevelChunk ×99 / AddActor
                                  s2c PlayStatus = 3（玩家已生成）
```

## 十一、网易自定义通道（ID 200）

Bedrock packet id **200 (0xc8)** 上是网易自己的通道，载荷 = `varint 头 + MessagePack`。

```python
["ModEventS2C", ["Minecraft", "aiPartnerCommand", "PermissionStateInit",
                 {"permission": {teleport, opencontainers, mine, build, op,
                                 attackmobs, doorsandswitches, attackplayers}}], nil]

["S2CHeartBeat", [{"is_64": nil, "t": 1795852513, "is_android": nil}], nil]
```

回包策略：**照抄原结构、只把消息名换成 `C2SHeartBeat`**，`t` 原样回显。
不复用 `packet.Unknown` 发包，因为它的 Marshal 会先写 varint 长度，而这条通道的载荷前面只有一个 varint 头（不是长度）。

实测心跳间隔约 3 分钟一次，不回会被踢：
`Disconnect(reason=110, message="netease.report.kick.hint")`。

## 十二、为了连上被迫做的四处 vendor 补丁

| 位置 | 问题 | 补法 |
|---|---|---|
| `go-raknet` conn.go | 握手协议版本写死 11，网易用 **8** | 改成可配置，默认 8 |
| gophertunnel `/minecraft/packet.go` | 包尾多余字节被判无效 | `DisconnectOnInvalidPackets=false` 时丢弃尾部 |
| gophertunnel `compression.go`+`encoder/decoder` | 网易批次是 `[0xfe]+raw DEFLATE`、**跨批次连续流**、无算法 id 字节 | 照网易实现重写（持久 writer + 只 Flush；解压侧累积状态）|
| gophertunnel `dial.go` | 无法注入外部登录链与私钥 | 加 `ChainData` / `ClientKey`；注册 `raknet-noping` 跳过「先 ping」 |

## 十三、两个自己踩过的坑（都被测试挡住了）

1. **心跳入队代码被后续重构悄悄删掉**：编译不报错（`hbCh` 仍被 goroutine 引用），
   表现是「挂着不掉线但心跳一直 0/0」。补回时必须放在 `!Trace` 提前返回**之前**。
2. **挂机循环用「每次读设 3 秒超时再重试」把内存顶爆**（一次跑掉十几 GB）。
   正确做法：阻塞读、把包丢弃，另开协程做统计。修完后内存稳定在 66~77 MB。

---

## 十四、NBT / SNBT（Tnze/go-mc）

SNBT 解析与渲染用 **[github.com/Tnze/go-mc/nbt](https://github.com/Tnze/go-mc)**，
Bedrock 的字节序用 gophertunnel 自带的 `minecraft/nbt`。桥在 `internal/nbtx`。

为什么两个库都要：

| | Tnze/go-mc | gophertunnel |
|---|---|---|
| SNBT（文本） | ✔ 完整（引号/转义/`1b` `2s` `4L` `1.5f`/数组）| 只有自己的 dump 格式 |
| Java 大端二进制 | ✔ | ✔ |
| Bedrock 网络 NBT（little endian + **zigzag varint**）| ✘ | ✔ |
| Bedrock 存档 NBT（固定长度 little endian）| ✘ | ✔ |

### 用法

```bash
# SNBT → 树 + 网络 NBT 字节
nc nbt --snbt '{a:1b,list:[{x:1}]}'

# 含双引号/中文时用文件（PowerShell 传原生 exe 会把内嵌引号弄坏）
nc nbt --snbt-file item.snbt

# 抓包里挖出的网络 NBT → 树 + SNBT
nc nbt --hex 0a0008044e616d65...
```

实测：

```
$ nc nbt --hex 0a0008044e616d65...
树:
  Name = minecraft:diamond_sword  (string)
  Count = 1  (uint8)
  Damage = 0  (int16)
  tag:
    display:
      Name = 剑  (string)
    Enchantments:
      [0]:
        id = 9  (int16)
        lvl = 5  (int16)

SNBT:
  {Count:1B,Damage:0S,tag:{display:{Name:"剑"},Enchantments:[{id:9S,lvl:5S}]},Name:"minecraft:diamond_sword"}
```

### Tnze/go-mc v1.20.2 的两个坑（都用测试钉住了）

1. **`[L;4,5]` 解析失败**，必须写 `[L;4L,5L]`（Long 数组元素要带 L 后缀）。
   而 `[I;1,2,3]`、`[B;1b,2b]` 反过来**不能**带后缀。
2. **它输出 int 数组写成 `[I;1I,2I]`，但自己又不认 `I` 后缀** ——
   「渲染再解析」会直接失败。`ToSNBT` 里做了归一化（去掉 `[I;...]` 里的 `I`），
   保证输出总能被 `ParseSNBT` 读回。

这两条不是我们的实现问题，是那个库解析器的推断逻辑如此，所以用测试把行为固定下来：
`TestLongArrayNeedsSuffix`、`TestIntArrayOutputIsParseable`。

---

## 十五、建筑切片（XZ 四叉，切到 16×16）

`internal/building` + `nc build slice`。

### 坐标系与切分规则

Minecraft 里 **X、Z 构成水平面，Y 是高度轴**，所以：

- 只在 **XZ 平面**上切，每块都是**整根 Y 柱子**，Y 不参与切分
- 每一刀横竖各切一次 → 4 块（中线切）；若只有一边超过目标尺寸，就只切那一边
  （另一边切出来会是 0 宽，没意义）
- 递归到每块 **X ≤ 16 且 Z ≤ 16** 为止，边缘块可以更小
- **每一刀回调一次**，作为客户端进度增量（`Cut{Step, Total, Depth, 矩形, Children}`）
- 区间用半开 `[X0,X1) × [Z0,Z1)`，相邻块不重叠也不漏

### 实测（炼丹宗.schematic）

```
规格    MCEdit .schematic  219×199×336 (X×Y×Z)  偏移 [-220 -198 0]  方块 2439810
切分    XZ 四叉，目标 16×16（Y 方向不参与，每块是整根柱子）

[  1/341   0.3%] 深度0  切 x 0..219  z 0..336 → 4 块
[  2/341   0.6%] 深度1  切 x 0..110  z 0..168 → 4 块
[  3/341   0.9%] 深度2  切 x 0..55   z 0..84  → 4 块
[  4/341   1.2%] 深度3  切 x 0..28   z 0..42  → 4 块
[  5/341   1.5%] 深度4  切 x 0..14   z 0..21  → 2 块
...
切分完成：341 刀 → 512 块，最大深度 5，用时 208ms
方块合计：2439810（体积内 2439810）
```

校验结果：**越界块 0**、面积和 73584 = 219×336（精确覆盖）、方块和 = 总体积。

### 命令

```bash
nc build slice <文件> [--target 16] [--limit 12] [--json]
```

`--json` 输出结构化结果（每块的 x0/x1/z0/z1/depth/blocks），便于喂给后续导入流程。

### 读文件时的两个坑

1. **gophertunnel 把字节数组解成定长数组**：14.6M 方块的 `.schematic` 解出来是
   `[14643216]uint8` 而不是 `[]byte`，直接类型断言会拿到 nil。
   `asBytes()` 用反射兼容 slice/array，同时处理 `uint8`/`int8` 元素。
2. **`flag` 遇到第一个非 flag 参数就停**：`build slice 文件 --json` 里的 `--json`
   会被忽略。所以先 `splitPathArg` 摘出路径，再解析其余参数。

### 进度显示格式

```
[增量：现在的切块数量/总切块数量] 速度/s
```

实测：

```
[增量：25/512] 24947.6/s
[增量：50/512] 19945.7/s
[增量：75/512] 16630.4/s
...
[增量：512/512] 17661.0/s
```

- 计数单位是**切块**（切出来的 16×16 柱状块），不是切分次数
- 速度 = 块/秒，累计平均
- 终端里用 `\r` 原地刷新；重定向到文件时按 5% 抽稀，避免刷出上千行
- `--verbose` 会把每一刀的明细也打出来，用同一种格式（`[增量：n/刀数]`）
- 时长不足 1ms 时速度显示 `--/s`：Windows 上 `time.Since` 可能返回 0，
  直接相除会得到 0（曾经显示成 `0.0/s`，看着像卡死）

---

## 十六、导入计划（每任务 16×16(XZ) × 20(Y)）

`nc build plan` 把切好的块再按 Y 分层，生成实际下发单位。

### 规则

| 项 | 值 |
|---|---|
| XZ 范围 | 一个切块（≤16×16） |
| Y 范围 | 一层（≤20，最后一层可能更短） |
| 任务尺寸 | 最多 16×20×16 |
| 落点 | `世界坐标 = 目标点 + 本地坐标`，默认目标点 `0 0 0` |
| 空任务 | 默认跳过（`--keep-empty` 保留） |

为什么 Y 要分批：服务端对单次操作范围有限制，一次灌整根 199 高的柱子会被拒。

### 实测（炼丹宗.schematic，落点 0 0 0）

```
计划    切块 16×16 (XZ) × Y 层 20  →  512 块 × 10 层 = 5120 槽位，跳过空块后 1703 任务
落点    0 0 0

[增量：85/1703] 1425.0/s
[增量：170/1703] 2850.0/s
...
汇总    1703 任务 / 2439810 方块 / 单任务最大 14×20×11（3080 方块）/ 空任务 0 / 用时 233ms

#1 块1 层0  本地 x 0..14 y 0..20 z 0..11 → 世界 x 0..14 y 0..20 z 0..11  (14×20×11, 1232 方块)
#2 块2 层0  本地 x 0..14 y 0..20 z 11..21 → 世界 x 0..14 y 0..20 z 11..21  (14×20×10, 1120 方块)
```

**5120 个槽位里有 3417 个是空的**（建筑上层大半是空气），跳过能省掉三分之二的往返。

### 命令

```bash
nc build plan <文件> [-x 0 -y 0 -z 0] [--ystep 20] [--target 16] \
                     [--keep-empty] [--align] [--limit 10] [--json]
```

`--align` 会把文件自带的 `WEOffset` 减掉，让结构**角落**落在目标点（默认不减，直接用本地坐标平移）。

### 进度分母的坑

第一版分母用了「槽位数」（5120），而实际任务只有 1703，显示成 `1703/5120` 永远跑不完。
现在先用 `CountJobsFilled` 扫一遍拿到真实数量，再生成计划（多花约 200ms）。

---

## 十七、导入执行 + 传送策略

`nc import` 真正遍历任务下发命令。传送规则按需求固定：

> 若某个导入区块在机器人半径 **r=32** 以外，就先传送到**该区块上方，Y 固定 350**。

### 两个刻意的判定选择

**① 距离只看 XZ 水平面，不含 Y**

传送高度是 350，而建筑在地面附近（y≈0）。如果把 Y 算进去，任何区块到
"y=350 的机器人"都隔着 300 多格 —— 规则永远命中、传了也还是超距，毫无意义。
服务端的范围限制本身也是水平范围，所以默认只看 XZ（`Options.IncludeY` 可开）。

**② 用"最远角"而不是区块中心**

中心在半径内、远端角却超出时，那些角的方块会被服务端拒。按最远角判能保证
整块都在半径内 —— 宁可多传一次，也不要放一半被拒。

### 实测（炼丹宗.schematic，落点 0 0 0，干跑）

```
任务    1703（每任务 ≤16×20×16）
落点    0 0 0   半径 32   传送高度 350

[传送] 任务 #3   距最远角 34.9 > 32  →  (7, 350, 26)
[传送] 任务 #5   距最远角 33.4 > 32  →  (21, 350, 5)
[传送] 任务 #20  距最远角 37.7 > 32  →  (21, 350, 37)
...
汇总    1703 任务 / 传送 191 次 / 命令 180102 条 / 覆盖 2439810 格 / 用时 115ms
```

机器人在 `500,64,500` 时：第一个任务距离 707.1 → 传送；总数 192 次。

180102 条命令按 100 条/秒约需 **30 分钟**。

### 命令

```bash
# 干跑（默认），只看策略与统计
nc import <文件> --from 0,0,0 [--radius 32] [--teleport-y 350] [--limit 6]

# 真机执行
nc import <文件> --live --addr <host:port> --key-file client_key.pem \
      --chain-file chain.json --name <昵称> --sid <sid> [--rate 100]
```

### 命令压缩

每个任务内做贪心盒合并：沿 X 扩 → 沿 Z 扩 → 沿 Y 扩，能合成一个长方体就发一条
`fill`，单个格子发 `setblock`。180102 条命令覆盖 2439810 格，平均 13.5 格/条。

### 方块名映射

`.schematic` 存的是数字 `(id, data)`，命令要名字。内置约 90 条常用映射
（`internal/building/legacy.go`），未命中的会输出 `legacy:id:data` 占位符 ——
看到这个前缀就是映射表缺项，服务端会直接报错。需要完整表时用
`building.LoadMapping("map.json")` 覆盖，格式 `{"1:0":"minecraft:stone"}`。

## 附：文档索引

按用途分组，方便查阅。**结论优先看前两份。**

### 结论类

**结论类**

- `考题最终成绩单.md`
- `load与load1的差异-实测记录.md`
- `告示牌文本被服务端过滤-逐字节证据.md`
- `完整包对照.md`

**技术分析类**

- `静态分析-PlayerAuthInput与flooding.md`
- `网易AuthInput线格式.md`
- `风控与封禁-反作弊上报.md`
- `gophertunnel-交互接口.md`
- `交互链路-告示牌与容器.md`

**使用类**

- `使用说明.md`
- `导出-mcworld.md`
- `dev-api-魔法指令.md`

**过程记录类**


### 测试

`scripts\e2e.ps1` —— 端到端验收：构建 → load 导入 → load1 导入 →
各自 export + blockdiff/itemdiff 比对。两条路径同一标准，全绿才 exit 0。

> 测试铁律：坐标必须 16 对齐。导入原点会被对齐（`origin &^ 15`），
> 导出窗口不会 —— 不对齐就会把前几格误报成「缺失」。

