适配 nemc 3.10.35 版本。

# nc 1.0.1

这一版把 beta 系列的全部修复收进正式版。

---

## 修复总览

| 项目 | 之前 | 现在 |
|---|---|---|
| 方块表规模 | 8289 条（1.19） | 16913 条（1.21.130） |
| 方块识别率 | 54.6% | 99.3% |
| 3163 块样本的导入失败数 | 818 条 | 4 条 |
| BDX 导出的方块名 | `dirt[dirt_type=normal]` | `dirt` |
| 彩色陶瓦 | 全部变成 `white_terracotta` | 按 `color` 正确拆分 |
| 解析进度条 | 停在 99% 消失 | 画满 100% |
| 导入时提示符 | 被进度条覆盖 | 进度条另起一行 |
| 干净建筑的失败计数 | 显示「失败 3 条」 | 0 条 |
| 调速上限 | 2000 条/秒 | 5000 条/秒 |
| 安装后的命令名 | 两个（`nc` / `nc-beta`） | 一个（`nc`） |

---

## 1. 方块表

**规模**

| | 条目数 | 说明 |
|---|---|---|
| 旧表 | 8289 | 来自 1.19，缺 1.20/1.21 新增方块 |
| 新表 | 16913 | 1.21.130 全量 |

**识别率**

| 阶段 | 匹配数 | 覆盖率 |
|---|---|---|
| 旧表直接匹配 | 4524 / 8289 | 54.6% |
| 状态键改名 | 6820 | 82.3% |
| 多候选匹配 | 7666 | 92.5% |
| 方块名拆分 | 8175 / 8230 | **99.3%** |

**新增能认出的方块**

```
copper_bulb        crafter          trial_spawner
vault              copper_grate     heavy_core
pale_oak_*         creaking_heart   resin_block
```

**文件体积**

| | 大小 |
|---|---|
| 旧表 | 387 KB |
| 新表 | 89 KB（条目多一倍，压缩率更高） |

---

## 2. 方块状态

**导出的方块名**

| 之前 | 现在 |
|---|---|
| `dirt["dirt_type"="normal"]` | `dirt` |
| `stone["stone_type"="stone"]` | `stone` |
| `stone["stone_type"="granite"]` | `granite` |
| `oak_planks["wood_type"="spruce"]` | `spruce_planks` |
| `log["old_log_type"="oak"]` | `oak_log` |
| `leaves["old_leaf_type"="oak"]` | `oak_leaves` |
| `stained_hardened_clay["color"="lime"]` | `lime_terracotta` |
| `coral_fan_hang["coral_hang_type_bit"=0]` | `tube_coral_wall_fan` |
| `wood["wood_type"="oak","stripped_bit"=0]` | `oak_wood` |
| `stone_block_slab["stone_slab_type"="sandstone"]` | `sandstone_slab` |
| `stone_block_slab["top_slot_bit"=1]` | `["minecraft:vertical_half"="top"]` |
| `warped_door["direction"=1]` | `["minecraft:cardinal_direction"="west"]` |
| `observer["facing_direction"=0]` | `["minecraft:facing_direction"="down"]` |

**颜色不再丢失**

同一栋楼导出的陶瓦分布：

| | white | lime | 其他 |
|---|---|---|---|
| 之前 | 152516 | 0 | 0 |
| 现在 | 6373 | 145774 | 按颜色分布 |

之前 `color` 字段被丢弃，所有彩色陶瓦都落成白色——导进去是一片白墙。

---

## 3. 导入执行

**失败数（3163 块样本）**

| | 命令失败数 |
|---|---|
| 之前 | 818 条 |
| 现在 | 4 条 |

**速度**

合并得好坏决定速度，与方块数量无关：

| 建筑类型 | 方块数 | 命令数 | 耗时 |
|---|---|---|---|
| 赛博朋克城 64³ | 16384 | 3 | 0.0 秒 |
| 赛博朋克城 128³ | 65536 | 201 | 约 2 秒 |
| 纯命令方块墙 | 2308 | 2538 | 68 秒 |

前两者每条 `fill` 覆盖 5461 块；后者每个方块的朝向、条件位、模式都可能不同，合并失败退化成单块。

**调速范围**

| | 下限 | 初始 | 上限 |
|---|---|---|---|
| 之前 | 20 | 200 | 2000 |
| 现在 | 20 | 200 | 5000 |

---

## 4. 终端显示

| 问题 | 之前 | 现在 |
|---|---|---|
| 解析进度条 | 停在 99% 然后消失 | 画满 100% 再收尾 |
| 导入时提示符 | 被进度条覆盖，看不到 `nc>` | 进度条另起一行，提示符常驻 |
| 进服期间输入 | 静默排队，用户以为卡住 | 明确提示「输入的命令会先排队」 |
| 凭据账号显示 | — | 始终打码（`you*@example.com`） |

---

## 5. 启动与交互

| 项目 | 之前 | 现在 |
|---|---|---|
| 启动界面 | 纯文字 | NcBuilder 字符画 + 版本号 + 构建时间 |
| 租赁服号 | 输错直接送去检索，60 秒退避 | 当场校验 8 位数字，错了立刻重问 |
| 密码输错 | 程序退出 | 提示重新输入，最多 3 次 |
| 配置目录 | `%APPDATA%\a`（源码包名） | `%APPDATA%\nc`，旧目录自动迁移 |
| `help` 列出的格式 | 含三种解析器不支持的 | 与实际一致 |
| 命令列表 | 三处不一致 | 统一 |
| 参数校验时机 | 先报「任务已启动」再报错 | 先校验再启动 |
| 导出参数错误 | 只说「参数错误」 | 说明缺几个、怎么给 |
| 文件找不到 | 只说「找不到」 | 带工作目录和缺失参数 |

---

## 6. 失败统计

| 命令 | 之前 | 现在 |
|---|---|---|
| `kill @e[type=item]` | 计入失败数 | 不计入 |

已清理掉落物时这条命令必然返回 `executeResult=false`（选择器匹配不到实体），一份干净的建筑也会显示「失败 3 条」。

---

## 7. 安装

**两条线，同名命令**

| | 仓库 | 安装 / 更新命令 |
|---|---|---|
| 正式版 | `ncbuilder` | `curl -fsSL https://raw.githubusercontent.com/zhangjietao888/ncbuilder/main/install.sh \| bash` |
| 测试版 | `ncbuilder-beta` | `curl -fsSL https://raw.githubusercontent.com/zhangjietao888/ncbuilder-beta/main/install.sh \| bash` |

装出来都叫 `nc`，同一个位置。**装之前会把目录里所有旧版本清干净**：

```
清理同目录下的旧版本：
  删除 /usr/local/bin/nc
  删除 /usr/local/bin/nc.bak
安装到 /usr/local/bin/nc
验证通过：nc 1.0.1
```

只删自己的程序（`--help` 认得出「我的世界」），系统的 netcat 不碰。

**装完会列一遍当前状态**

```
系统里的 nc 相关命令：
  nc           nc 1.0.1
               /usr/local/bin/nc
```

**装到哪**

| 环境 | 路径 |
|---|---|
| Termux | `$PREFIX/bin/nc` |
| Linux（有写权限） | `/usr/local/bin/nc` |
| Linux（无写权限） | `~/.local/bin/nc` |

---

## 8. 其它

| 项目 | 说明 |
|---|---|
| 方块实体 id | 修正驼峰映射（`CommandBlock` / `StructureBlock` / `JigsawBlock` / `Music` 等） |
| 传送高度 | 新增 `NC_TP_Y` 可覆盖，默认 300 |
| 断点续导 | 掉线、被踢、手动 `stop` 后可从断点接上 |
| 分片导入 | 超过 128×64×128 自动分段，单片失败跳过继续 |
| 空气过滤 | 不再下发空 `setblock` |

---

## 已知限制

| 限制 | 说明 |
|---|---|
| 方块表 57 条无映射 | 0.7%，`chain`、`sculk_sensor` 等边缘方块 |
| 纯命令方块建筑慢 | 方块状态各异，无法批量合并 |
| 命令文本部分文件不落地 | 方块和朝向正常，文本有时丢失；`NC_CB_BLOCKACTORDATA=1` 可切换路径对照 |
| 依附型方块 | 无支撑的火把、藤蔓、脚手架会消失 |
| `poolId` 118 的 BDX | 只带 117 的映射表 |

---

## 产物

| 文件 | 大小 |
|---|---|
| `nc-windows-amd64.exe` | 25.0 MB |
| `nc-linux-amd64` | 24.7 MB |
| `nc-linux-arm64` | 23.9 MB |
| `nc-linux-amd64.tar.gz` | 8.5 MB |
| `nc-linux-arm64.tar.gz` | 8.0 MB |
| `check-nc-windows-amd64.exe` | 6.4 MB |
| `check-nc-linux-amd64` | 6.2 MB |
| `check-nc-linux-arm64` | 5.9 MB |
| `nc-source-1.0.1.tar.gz` | 5.1 MB |
| `sha256.txt` | — |

---

## 升级注意

| 项目 | 说明 |
|---|---|
| 方块名写法 | 导出的是 1.21.130 写法（`dirt` 而非 `dirt[dirt_type=normal]`） |
| 导入速率 | 默认上限提到 5000；服务端吃紧时用 `-rate 1000` |
| 传送高度 | 仍是 300；大建筑底部缺块时可试 `NC_TP_Y=-60` |
| 安装 | 更新会删掉同目录下的旧版本，统一到 `nc` |
