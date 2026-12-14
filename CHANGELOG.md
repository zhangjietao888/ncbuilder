适配 nemc 3.10.35 版本。

# nc 1.0.1

---

## 修复一览

| # | 问题 | 修复 |
|---|---|---|
| 1 | 方块表停在 1.19，缺 1.20/1.21 新增方块 | 补到 1.21.130 全量 16913 条 |
| 2 | NEMC 运行时 ID 与 MC 运行时 ID 对不上 | 按旧表降射关系重建映射，8175/8230 |
| 3 | 查不到的方块返回 ID 0，撞上合法方块 | 加 `invalidNEMC` 哨兵区分 |
| 4 | 查表先把新名倒回旧名，导致查不到 | 改成先查原名再回退 |
| 5 | BDX 导出的状态名是旧写法，`setblock` 被拒 | 补 20 类拆名规则 + 方向分流 |
| 6 | `color` 状态被白名单丢弃，彩色陶瓦全变白 | 补进白名单并映射成独立方块名 |
| 7 | 解析进度条停在 99% 消失 | 画满 100% 再收尾 |
| 8 | 导入时提示符被进度条覆盖 | 进度条另起一行 |
| 9 | 进服期间输入静默排队，无提示 | 明确提示会排队 |
| 10 | `kill @e[type=item]` 的正常失败计入失败数 | 排除出失败统计 |
| 11 | 方块实体 id 拼成 `Command_block` | 改成驼峰 `CommandBlock` 等 |
| 12 | 调速上限 2000 | 提到 5000 |
| 13 | 安装后可能同时存在多个 nc | 装之前清空所有旧版本 |
| 14 | 看不出系统里有几个 nc、各自什么版本 | 装完扫描并列出 |

---

## 方块

**映射表**

| | 条目数 | 数据来源 |
|---|---|---|
| 旧 | 8289 | 1.19 |
| 新 | 16913 | 1.21.130 |

**识别率**

| 阶段 | 匹配数 | 覆盖率 |
|---|---|---|
| 旧表 | 4524 / 8289 | 54.6% |
| 加状态键改名 | 6820 | 82.3% |
| 加多候选匹配 | 7666 | 92.5% |
| 加方块名拆分 | 8175 / 8230 | 99.3% |

**新增可识别方块**

```
copper_bulb      crafter        trial_spawner    vault
copper_grate     heavy_core     pale_oak_*       creaking_heart
resin_block      resin_brick    pale_moss_*      eyeblossom
```

**文件体积**

| | 大小 |
|---|---|
| 旧表 | 387 KB |
| 新表 | 89 KB |

---

## 状态

**导出的方块名**

| 之前 | 现在 |
|---|---|
| `dirt["dirt_type"="normal"]` | `dirt` |
| `dirt["dirt_type"="coarse"]` | `coarse_dirt` |
| `stone["stone_type"="stone"]` | `stone` |
| `stone["stone_type"="granite"]` | `granite` |
| `stone["stone_type"="granite_smooth"]` | `polished_granite` |
| `oak_planks["wood_type"="spruce"]` | `spruce_planks` |
| `log["old_log_type"="oak"]` | `oak_log` |
| `leaves["old_leaf_type"="oak"]` | `oak_leaves` |
| `wood["wood_type"="oak","stripped_bit"=0]` | `oak_wood` |
| `wood["wood_type"="oak","stripped_bit"=1]` | `stripped_oak_wood` |
| `stained_hardened_clay["color"="lime"]` | `lime_terracotta` |
| `stained_hardened_clay["color"="white"]` | `white_terracotta` |
| `coral_fan_hang["coral_hang_type_bit"=0]` | `tube_coral_wall_fan` |
| `coral_fan_hang2["coral_hang_type_bit"=1]` | `fire_coral_wall_fan` |
| `coral_fan_hang3` | `horn_coral_wall_fan` |
| `stone_block_slab["stone_slab_type"="sandstone"]` | `sandstone_slab` |
| `stone_block_slab["top_slot_bit"=1]` | `["minecraft:vertical_half"="top"]` |
| `warped_door["direction"=1]` | `["minecraft:cardinal_direction"="west"]` |
| `observer["facing_direction"=0]` | `["minecraft:facing_direction"="down"]` |
| `amethyst_cluster["facing_direction"=0]` | `["minecraft:block_face"="down"]` |
| `colored_torch_rg["color_bit"=0]` | `colored_torch_red` |
| `chemistry_table["chemistry_table_type"="compound_creator"]` | `compound_creator` |

**颜色拆分**

同一栋楼导出的陶瓦分布：

| | white | lime | 其余 |
|---|---|---|---|
| 之前 | 152516 | 0 | 0 |
| 现在 | 6373 | 145774 | 按各自 `color` |

---

## 导入

**失败数**（3163 块样本）

| | 命令失败数 |
|---|---|
| 之前 | 818 |
| 现在 | 4 |

**速度**

| 建筑 | 方块数 | 命令数 | 耗时 |
|---|---|---|---|
| 赛博朋克城 64³ | 16384 | 3 | 0.0 秒 |
| 赛博朋克城 128³ | 65536 | 201 | 约 2 秒 |
| 纯命令方块墙 | 2308 | 2538 | 68 秒 |

**调速**

| | 下限 | 初始 | 上限 |
|---|---|---|---|
| 之前 | 20 | 200 | 2000 |
| 现在 | 20 | 200 | 5000 |

**新增环境变量**

| 变量 | 作用 |
|---|---|
| `NC_TP_Y` | 传送高度，默认 300；负数表示相对建筑底部偏移 |

---

## 终端

| 项目 | 之前 | 现在 |
|---|---|---|
| 解析进度条 | 停在 99% | 画满 100% |
| 导入时提示符 | 被进度条覆盖 | 常驻，进度条另起一行 |
| 进服期间输入 | 静默排队 | 明确提示会排队 |
| 进度行占用 | 多个进度互相覆盖 | 同一时刻只占一行 |
| 非 TTY 输出 | 进度刷屏 | 不打印进度行 |

---

## 启动与交互

| 项目 | 之前 | 现在 |
|---|---|---|
| 启动界面 | 纯文字 | 字符画 + 版本号 + 构建时间 + 目标平台 |
| 租赁服号 | 输错直接检索 | 校验 8 位数字，错了当场重问 |
| 密码输错 | 退出程序 | 提示重输，最多 3 次 |
| 配置目录 | `%APPDATA%\a` | `%APPDATA%\nc`，旧目录自动迁移 |
| `help` 列出的格式 | 含不支持的三种 | 与实际一致 |
| 命令列表 | 三处不一致 | 统一 |
| 参数校验时机 | 先报「已启动」再报错 | 先校验再启动 |
| 导出参数错误 | 只说「参数错误」 | 说明缺几个、怎么给 |
| 文件找不到 | 只说「找不到」 | 带工作目录和缺失参数 |
| 账号显示 | 明文 | 始终打码 |

---

## 安装

**两条线**

| | 仓库 | 命令 |
|---|---|---|
| 正式版 | `ncbuilder` | `curl -fsSL https://raw.githubusercontent.com/zhangjietao888/ncbuilder/main/install.sh \| bash` |
| 测试版 | `ncbuilder-beta` | `curl -fsSL https://raw.githubusercontent.com/zhangjietao888/ncbuilder-beta/main/install.sh \| bash` |

两条线装出来都叫 `nc`。

**安装行为**

| 项目 | 说明 |
|---|---|
| 安装前 | 删除目标目录下 `nc` / `ncbuilder` / `nc-beta` / `ncbuilder-beta` 及各自 `.bak` |
| 删除范围 | 只删 `--help` 含「我的世界」的程序，系统 netcat 不动 |
| 安装后 | 列出目录里所有 nc 相关命令、版本号、绝对路径 |
| 版本覆盖 | `releases/latest`，重跑命令即升级 |

**安装路径**

| 环境 | 路径 |
|---|---|
| Termux | `$PREFIX/bin/nc` |
| Linux（可写） | `/usr/local/bin/nc` |
| Linux（不可写） | `~/.local/bin/nc` |

**离线安装**

| 变量 | 作用 |
|---|---|
| `NC_LOCAL_TARBALL` | 指向本地 tar.gz，跳过下载 |
| `NC_VERSION` | 指定版本，如 `v1.0.1` |

---

## 其它

| 项目 | 说明 |
|---|---|
| 方块实体 id | `CommandBlock` / `StructureBlock` / `JigsawBlock` / `EndPortal` / `Music` / `FlowerPot` / `Skull` |
| 断点续导 | 掉线、被踢、`stop` 后从断点接上 |
| 分片导入 | 超过 128×64×128 自动分段，单片失败跳过 |
| 空气过滤 | 不下发空 `setblock` |
| 附件方块分趟 | 先普通方块，再放依附型（拉杆、告示牌） |
| 常加载区 | 同一时刻只保留 1 个，避免撞上限 |
| 掉落物清理 | 每 30 秒 `kill @e[type=item]`，失败不计入统计 |

---

## 已知限制

| 限制 | 数量/说明 |
|---|---|
| 方块表无映射 | 57 条（0.7%）：`chain`、`sculk_sensor`、`stone_slab_type_4=stone` 等 |
| 纯命令方块建筑 | 每块状态各异，无法批量合并 |
| 命令文本 | 部分文件不落地；`NC_CB_BLOCKACTORDATA=1` 可切换路径 |
| 依附型方块 | 无支撑的火把、藤蔓、脚手架会消失 |
| `poolId` 118 的 BDX | 只带 117 的映射表 |
| `wooden_door` 带状态 | 少量失败 |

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
| 方块名写法 | 导出为 1.21.130 写法 |
| 导入速率 | 默认上限 5000；服务端吃紧时 `-rate 1000` |
| 传送高度 | 默认 300；底部缺块时 `NC_TP_Y=-60` |
| 安装 | 更新会删掉同目录旧版本，统一到 `nc` |
