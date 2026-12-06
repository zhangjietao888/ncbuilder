# ncbuilder

网易《我的世界》中国版（基岩版，协议 898）租赁服**建筑导入/导出**命令行工具。

把本地建筑文件（`.mcworld` / `.schematic` / `.bdx`）按方块逐个铺到租赁服世界里，
再原样导出回来做逐项比对——方块、方块实体 NBT、命令文本、容器物品。

```
实测数据（481×256×700 大建筑，3,569,214 方块）
  导入：356 秒，10,016 方块/秒
  导出：区域级抓取，含完整方块实体 NBT
```

## 它能做什么

| 能力 | 说明 |
|---|---|
| **导入** | `load1` 新算法（中点切分 + 两阶段下发）／`load` 旧算法（16³ 切块） |
| **导出** | 区块级抓取 + 子区块 + 方块实体尾巴，输出 `.mcworld` |
| **断点续导** | 按片记录进度，断线重连后自动从断点继续 |
| **验证** | `nbtdiff` / `blockdiff` / `itemdiff` 逐项比对源文件与导出结果 |
| **多机器人** | 一个账号解析地址，多个机器人并发导入 |
| **结构通道** | `/structure save` + `/structure load`，可搬运带 NBT 的方块 |
| **文件格式** | `.mcworld`（网易/标准布局）· `.schematic` · `.bdx` · `.mcstructure` |

## 快速开始

```bash
# 编译
go build -o nc.exe ./cmd/a

# 第一次运行会问：账号、密码、服号、租赁服密码
./nc.exe

# 或者一次给全（适合脚本）
./nc.exe -u your-account@example.com -P YOUR_PASSWORD \
         -c 10000000 -p SERVER_PASSWORD

# 进服后
nc> load1 "C:\path\to\building.mcworld" set 5000 64 5000
nc> export out 4992 0 4992 6128 319 5104 .
nc> quit
```

### 命令行参数（常用）

```
-c <服号>          租赁服号（8 位数字）
-p <密码>          租赁服密码（服务器设了密码才需要，会记住）
-u <账号> -P <密码>  网易账号
-name <名字>       机器人显示名
-addr <host:port>  强制指定服务器地址（跳过 world-enter）
-notify @a         游戏内进度播报给谁
-no-notify         关闭游戏内播报
-relogin           忽略已保存凭据，重新登录
-memstats 1m       每 1 分钟打印内存/协程统计（排障用）
```

### REPL 命令

```
load1 <文件> set <x> <y> <z>    导入（新算法，推荐）
load  <文件> set <x> <y> <z>    导入（旧算法，16³ 切块）
export <名> <x1 y1 z1> <x2 y2 z2> [目录]   导出为 .mcworld
reload1                         续导上次未完成的任务
reload <x y z>                  补导单块 16³
stop                            中止当前导入（机器人仍在线）
status                          连接状态 / 位置 / 回执统计
testcheck                       对当前世界做一次自检
structget <x1 y1 z1> <x2 y2 z2> 结构通道读取
structpush <x> <y> <z>          结构通道写入
quit                            退出
```

## 环境变量（排障/调优）

```
NC_LOAD1_MAX_CPS       导入命令速率上限（条/秒，默认 2400）
NC_LOAD1_MAX_RATE      导入块速率上限（块/秒，默认按延迟自适应，天花板 20000）
NC_KILL_ITEM_INTERVAL  导入期间清理掉落物的间隔（默认 30s）
NC_LOG_JOB=1           打印每个任务的详情
NC_LOG_PHASE=1         打印两阶段下发的计数
NC_LOG_CMDFAIL=1       只打印失败命令
NC_GRAB_RAW=<目录>     把收发的原始包落盘（排障）
```

## 已知限制

这些是**服务端策略**限制，不是实现问题。实测确认：

| 项目 | 状态 | 原因 |
|---|---|---|
| 方块 / 方块实体 NBT / 命令文本 / 容器物品 | ✅ 可完整导入导出 | — |
| **告示牌文字** | ❌ 无法经协议写入 | `BlockActorData` 的文本被服务端静默丢弃；点击开编辑器要 `StartItemUseOn`，一发包就断连 |
| **物品改名 / 附魔** | ❌ 同上 | 铁砧方案要点击，同样断连；`replaceitem` 带 NBT 一律 fail |
| 附魔（单件） | ⚠️ 部分可行 | `/enchant @s <名称> <等级>` 可用，但物品进容器仍需结构模板 |

**能绕过限制的唯一办法**：`/structure save` + `/structure load` 搬运真实世界里已有的方块——
这条路不需要我们构造 NBT，服务端抓什么就摆什么。详见 `docs/结构通道实测-structpush无效.md`。

## 文档

`docs/` 下有 30+ 份，按主题分组（见 `docs/README.md`）：

```
导入算法推导.md              为什么这么切、为什么两阶段
导出-mcworld.md              导出流程与格式
交互链路-告示牌与容器.md      写 NBT 的四条通道与各自结果
结构通道实测-structpush无效.md 结构模板通道的边界
租赁服密码.md                world-enter 的密码校验
断线检测.md                  看门狗与静默判定
告示牌NBT规范化.md           颜色归一与新旧格式兼容
prism的实现架构.md           对照实现（反编译分析）
```

## 依赖

```
github.com/sandertv/gophertunnel   基岩版协议（vendored 到 third_party，适配网易 898）
github.com/sandertv/go-raknet      RakNet
```

`third_party/` 里的协议库针对网易的字段差异做过调整（`PlayerAuthInput` 布局、
`BlockActorData` 的 NBT 编码、子区块尾巴等），不是上游原样。

## 致谢

```
PhoenixBuilder (FastBuilder)    基岩版导入的经典实现，load1 的切分思路来自它
flowers-for-machines            NBT 分类型处理、告示牌颜色归一（internal/signnbt 移植自它）
neomega-kernel                  进服序列的交叉验证
gophertunnel / go-raknet        协议层
```

## License

MIT，见 `LICENSE`。
