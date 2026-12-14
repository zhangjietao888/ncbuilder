适配 nemc 3.10.35 版本。

---

# nc 1.0.1 更新报告

版本号：`nc 1.0.1`
发布日期：2026-12-14
适用环境：网易《我的世界》中国版租赁服，服务端版本 1.21.130

---

## 摘要

这一版补全了运行时的方块映射表，修正了导入时状态名不转换的问题，并修掉导入过程中的四个交互缺陷。

方块表是主体。它决定了 `.bdx` 能认出哪些方块——上一版的表停在 1.19，1.20/1.21 新增的方块（`copper_bulb`、`crafter`、`trial_spawner` 等）一律解析失败被跳过。补全后识别率从 54.6% 提到 99.3%。

同时修掉了 BDX 导入时状态名不转换的问题：`dirt_type`、`stone_type`、`color` 这类在 1.20 被扁平化的状态，会被原样塞进 `setblock`，服务端判成非法方块直接丢弃。表现是「彩色陶瓦全变白」「花岗岩变普通石头」，肉眼很难发现。

四个交互缺陷：解析进度条停在 99%、进服期间输入被缓冲却不提示、导入时提示符被进度条覆盖、清理掉落物的正常失败被计入失败数。

---

## 1. 适配 nemc 3.10.35

方块映射表按 nemc 3.10.35 的运行时编号重建。

---

## 2. 方块表补全

### 2.1 原状

`mapping.gob.brotli` 里存的是 `NEMC 运行时 ID → 方块名 + 状态` 的双向映射，原本来自 PhoenixBuilder 的 `blockmapping_nemc_2_5_15_mc_1_19`：

```
RIDToMCBlock      8289 条
NEMCRidToMCRid    8230 条
```

1.21.130 实际有 **16913 个方块状态**，缺一半以上。

### 2.2 做法

新数据来自 pmmp 的 `canonical_block_states.nbt`（16913 条，按 runtimeId 顺序）。但不能直接替换——两边的顺序完全不同：

```
旧表 [0] = blue_candle candles:0 lit:0
新表 [0] = cyan_terracotta
新表 [2] = blue_candle candles:0 lit:0
```

新表开头多 2 条，之后每插入一个新方块就整体后移，差值范围 `+2 ~ +12166`。

所以用**旧表的降射关系反推**：

```
旧表 NEMCRidToMCRid[i] = j，RIDToMCBlock[j] 是方块 X
新表里 X 的 key 匹配到下标 k
→ NEMCRidToMCRid_new[i] = k
```

这样得到的是实测映射，不是「假设恒等」。

### 2.3 状态名不是全局改名

初版按「`facing_direction` → `minecraft:cardinal_direction`」统一转换，结果告示牌解析失败：

```
新表 darkoak_wall_sign: facing_direction:0
旧表 darkoak_wall_sign: facing_direction:0
```

两边一模一样，转换后反而对不上——说明告示牌的 `facing_direction` 没改名，只有门、栅栏门、熔炉这类改了。

改成多候选匹配：每个方块同时试几种写法（原样、全转换、只转 `direction`、只转 `facing_direction`、只转 `top_slot_bit`），任意一种命中即算成功。这一条把匹配数从 6820 提到 7666。

### 2.4 两套命名体系

剩下的缺口不是状态问题，是方块名本身不同：

```
wood                  → oak_wood / stripped_oak_wood
stained_hardened_clay → white_terracotta / lime_terracotta …
stone_block_slab      → smooth_stone_slab / oak_slab / …
lava_cauldron         → cauldron（液态靠状态区分）
coral_fan_hang        → tube_coral_wall_fan（靠方块名后缀 + type_bit 区分五种珊瑚）
colored_torch_rg      → colored_torch_red（不是 red_torch）
```

补了一套拆名规则，覆盖颜色、木材、原木、树叶、石头、砂岩、珊瑚、花草、台阶、化学台、炼药锅、TNT、彩色火把等 20 类。

### 2.5 结果

```
原状   4524 / 8289    54.6%
现在   8175 / 8230    99.3%
```

文件从 387 KB 降到 89 KB（压缩率更高）。

剩余 57 条（0.7%）是 `stone_block_slab4 + stone_slab_type_4=stone`、`chain`、`sculk_sensor` 这类边缘方块，建筑里几乎不会出现。

### 2.6 两个查表缺陷

换表后暴露的：

**一、查不到的方块返回运行时 ID 0**

```
dirt -> nemc 0 -> blue_candle
```

未映射的位置填的是 0，而新表的 id 0 是 `blue_candle`——合法方块。两者混在一起，所有映射失败的方块都会拿到蓝蜡烛的 ID。

修法：加 `invalidNEMC = 0xFFFFFFFF` 哨兵，加载时反向扫一遍把没被引用的位置改成哨兵。

**二、旧名回退顺序错了**

```
oak_planks -> NEMCRuntimeID 查不到
```

查表时先把新名倒回旧名再查，但新表存的就是新名字，旧名（`planks`）不存在。

修法：先查原名，查不到再试旧名。

---

## 3. BDX 的状态名转换

### 3.1 问题

状态转换只处理台阶、石砖、石英、`light_block`、门的方向这几类。`dirt_type`、`stone_type`、`color` 这些会被原样保留：

```
导出方块名：minecraft:dirt["dirt_type"="normal"]
           minecraft:stone["stone_type"="stone"]
```

1.21.130 的 `dirt` 没有 `dirt_type`，`stone` 没有 `stone_type`。带上去 `setblock` 被判成非法方块，服务端静默丢弃。

### 3.2 更隐蔽的一个：颜色被吞

```
修复前：white_terracotta × 152516
修复后：lime_terracotta 145774 + white_terracotta 6373
```

`color` 状态被白名单挡住丢掉之后，所有颜色的陶瓦都成了 `white_terracotta`——导进去是一片白墙。用户能看出「颜色不对」，但看不出是「状态字段丢了」。

### 3.3 做法

新增 `internal/blockmap/nemc_states.go`，在状态转换的 Java 分支之前插入 `modernNEMC`：

```go
curName := name
if nn, ns, ok := modernNEMC(bare, st); ok {
    curName = nn
    st = ns
}
newName := ModernName(curName)
```

规则集（20 类）：

```
颜色拆名    color=red + wool → red_wool
木材拆名    wood_type=spruce + planks → spruce_planks
石头拆名    stone_type=granite → granite
原木拆名    old_log_type=oak → oak_log
树叶拆名    old_leaf_type=oak → oak_leaves
陶瓦拆名    color=lime + stained_hardened_clay → lime_terracotta
珊瑚拆名    coral_color=blue → tube_coral
台阶材质    stone_slab_type=sandstone → sandstone_slab
状态改名    top_slot_bit → minecraft:vertical_half
方向分流    direction / facing_direction → cardinal / block_face / facing_direction（按方块白名单）
```

方向状态的分流用白名单，不搞一刀切：

```go
// 转 cardinal：门、栅栏门、箱子、熔炉、南瓜、讲台、营火、末地传送门框
// 转 block_face：紫水晶系列、避雷针
// 转 facing_direction：观察者
// 保留原样：告示牌、化合物创建器
```

### 3.4 白名单补三个键

`minecraft:vertical_half`、`minecraft:block_face`、`minecraft:facing_direction` 原来不在白名单里，会被丢掉。

---

## 4. 解析进度条停在 99%

```go
if done >= total {
    uiRelease("parse")   // 直接释放，永远画不到 100%
    return
}
```

改成先画 100% 再释放：

```go
if done >= total {
    uiRenderForce("parse", "  解析建筑 100%%（%s / %s）", ...)
    uiRelease("parse")
    return
}
```

配了 `uiRenderForce`——普通进度刷新有 100ms 节流，解析只要 3ms 的话那一帧 100% 会被挡掉，用户看到的还是 99%。

---

## 5. 进服期间输入被缓冲但没有提示

进服流程有 10 秒世界加载 + 命令通道等待。这期间敲的命令会被缓冲，命令行启动后一次性执行。

补一句说明：

```
已进服（机器人名字：xxx），等待 10 秒让世界加载稳定...
这段时间输入的命令会先排队，等命令通道就绪后按顺序执行
```

---

## 6. 导入时看不到提示符

### 6.1 现象

进度条用回车原地刷新，而提示符 `nc> ` 打印后阻塞等输入——进度条就在这期间把提示符覆盖了。

用户看到满屏进度，以为导入期间不能输入命令。

### 6.2 修法

进度行仲裁模块加提示符感知：

```go
var uiPromptShown bool   // 提示符是否占着一行
var uiPromptPending bool // 刚打完、还没换行

func uiPrompt(s string) {
    uiPromptShown = true
    uiPromptPending = true
    fmt.Print(s)
}

// 渲染进度行时
if uiPromptShown && uiPromptPending {
    fmt.Print("\n")   // 另起一行，别覆盖提示符
    uiPromptPending = false
}
```

提示符留在原行，进度条在下一行刷新。

---

## 7. 调速上限提高

```go
// 改前
maxRate = 2000
// 改后
maxRate = 5000
```

导入走的是不等回执的通道，服务端能承受 10000+ 块/秒。上限从 2000 抬到 5000，初始保持 200——起步保守，让自适应按实际 RTT 往上加。

想顶到上限：`-rate 5000 -no-adaptive`。

---

## 8. 清理掉落物的失败被计入失败数

```
导入完成，回执 201 条 / 失败 84 条
落盘的失败命令：kill @e[type=item] × 3
```

`kill @e[type=item]` 在没有掉落物时选择器匹配不到实体，服务端返回 `executeResult=false`——这是预期行为，不是导入失败。

修法：

```go
if found && !okResult {
    if cs, _ := cmd.(string); !isNoopFailCmd(cs) {
        c.cmdFail.Add(1)
    }
    c.Logf("[fail] %v", cmd)
}
```

```go
func isNoopFailCmd(cmd string) bool {
    c := strings.TrimPrefix(strings.TrimSpace(cmd), "/")
    if !strings.HasPrefix(c, "kill ") { return false }
    return strings.Contains(c, "@e[type=item]") || strings.Contains(c, "type=item")
}
```

一份干净的建筑不会再显示「失败 3 条」。

---

## 9. 方块实体 id 映射

```
改前：默认分支把小写名首字母大写就完事
     结果 "Command_block"（下划线还在）
```

Bedrock 要求的方块实体 id 是驼峰形式。补了映射：

```go
case "command_block", "chain_command_block", "repeating_command_block":
    return "CommandBlock"
case "structure_block":  return "StructureBlock"
case "jigsaw_block", "jigsaw": return "JigsawBlock"
case "end_portal":       return "EndPortal"
case "noteblock", "note_block": return "Music"
case "flower_pot":       return "FlowerPot"
case "skull", "skeleton_skull", "wither_skeleton_skull": return "Skull"
```

留了对照开关 `NC_CB_BLOCKACTORDATA`。

---

## 10. 传送高度参数

`TeleportY` 默认 **300**（服务端行为验证过的值：机器人是「AI 伙伴」实体，服务端会把它拉回原位，tp 到别的高度维持不住）。

新增 `NC_TP_Y` 环境变量可覆盖：

```
NC_TP_Y=300   （默认）
NC_TP_Y=100   固定在 y=100
NC_TP_Y=-60   站到建筑底部下方 60 格
```

---

## 11. 安装脚本

两个仓库各有一套，命令名不同，可以同时装：

| | 仓库 | 命令名 |
|---|---|---|
| 正式版 | `ncbuilder` | `nc` |
| 测试版 | `ncbuilder-beta` | `nc-beta` |

脚本做三件事：

**一、装之前清空同目录下所有旧版本**

命令名有好几个（`nc` / `nc-beta` / `ncbuilder`），目录里同时躺着两个时，用户敲老名字就会跑到老版本上，以为更新没生效。现在装之前先扫一遍，连同 `.bak` 一起删掉，只留这次要装的那个。

只删自己的程序：`--help` 前几行认得出「我的世界」才动手，系统的 netcat 不碰。

**二、装完扫描系统里所有 nc\***

```
系统里的 nc 相关命令：
  nc           （版本未知）
               /usr/bin/nc
  nc           nc 1.0.1
               /usr/local/bin/nc
```

**三、检测历史污染**

如果 `nc` 的位置上装的是测试版，会明确指出来并给出清理命令。

---

## 12. 实测

### 12.1 速度

大块同种方块能合并成少数几条命令：

```
64×64×64 一块    16384 块 → 3 条命令 → 0.0 秒（每条覆盖 5461 块）
128×128×128 一块 65536 块 → 201 条命令
```

纯命令方块墙因为每个方块的朝向/条件位/模式都不同，合并失败退化成单块 `setblock`，速度受方块性质限制。

### 12.2 测试

```
go test -count=1 ./...    13 个包全部通过
三平台交叉编译             通过
```

---

## 13. 已知限制

**方块表仍有 57 条无映射**（0.7%）。都是边缘方块。

**纯命令方块建筑导入慢**。受方块性质限制，无法批量合并。

**服务端会丢弃部分 NBT 写入**。命令方块的文本在部分文件上不落地，`NC_CB_BLOCKACTORDATA=1` 可切换到另一条路径对照。

**依附型方块会缺一部分**。无支撑的火把、藤蔓、脚手架在放置后会消失。

---

## 14. 产物

```
nc-windows-amd64.exe          25.0 MB
nc-linux-amd64                24.7 MB
nc-linux-arm64                23.9 MB
nc-linux-amd64.tar.gz          8.5 MB
nc-linux-arm64.tar.gz          8.0 MB
check-nc-windows-amd64.exe     6.4 MB
check-nc-linux-amd64           6.2 MB
check-nc-linux-arm64           5.9 MB
sha256.txt
```

---

## 15. 升级注意

**方块表内容变了，体积反而小了**。旧表 387 KB，新表 89 KB——内容变多但压缩率更高。

**导入的默认速率提高**。如果服务端开始丢方块，用 `-rate 1000` 退回保守值。

**传送高度仍是 300**。大建筑上如果发现底部方块缺失，可以试 `NC_TP_Y=-60`。

**导出的方块名是新写法**。`dirt` 而不是 `dirt[dirt_type=normal]`，`lime_terracotta` 而不是 `white_terracotta`。

**安装脚本会清掉同目录下的旧版本**。如果之前用的是别的名字（`ncbuilder`），更新后那个文件会被删掉，统一到 `nc`。

---

## 致谢

**pmmp/BedrockData** 提供 `canonical_block_states.nbt`（16913 个方块状态），这一版的方块表以它为基准。

**PhoenixBuilder** 的 NEMC 映射表是旧表来源，拆名规则也参考了它的 `block_names.py`。

**gophertunnel** 提供 Bedrock 协议实现。

**neomega** 的启动界面提供了信息组织方式的思路。
