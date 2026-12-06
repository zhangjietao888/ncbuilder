
# structpush / structget 通道实测（2026-12-06）

nc 里其实早就实现了两条「结构模板」通道（来自 Fatalder 的实现）：

```
internal/dial/structget.go    RequestStructure(name, pos, size)  读结构
internal/dial/structpush.go   PushStructure(name, pos, tmpl)     写结构
cmd/a/struct.go               structget / structpush 两个 REPL 命令
```

structpush 造的模板内容（代码里写死的）：

```
箱子 minecraft:chest
  Items[0] = diamond_sword
    tag.display.Name = "§b雨川之刃"        <- 改名
    tag.ench = [{id:9, lvl:5}]             <- 附魔锋利 V
告示牌 minecraft:birch_standing_sign
  FrontText.Text = "永恒"                   <- 文字
```

## 实测结果

### structpush：命令全成功，内容不落地

```
nc> structpush 25490 130 25490 mystructure:ncprobe2
  通过 已推送结构 mystructure:ncprobe2（3x3x3，含箱子+告示牌）

nc> /structure load mystructure:ncprobe2 25490 130 25490
  已加载名为mystructure:ncprobe2的结构

nc> /testforblock 25490 130 25490 minecraft:chest
  [fail]                                    <- 箱子不存在

nc> /testforblock 25491 131 25490 minecraft:birch_standing_sign
  [fail]                                    <- 告示牌不存在
```

两个命令都回「成功」，但方块一个都没出现。
说明服务端收下了 `StructureTemplateDataResponse`（含 NBT），但没有真正存进结构库。

### structget：服务端根本不回

```
nc> structget 25390 130 25390 25392 132 25392 ncg1
  失败 所有组合都没响应（最后错误：6s 内没收到结构响应）
```

四组候选（带/不带 `mystructure:` 前缀 x ExportFromSave / QuerySavedStructure）
全部超时 -- 服务端对 `StructureTemplateDataRequest` 不响应。

## 为什么这很重要

`structpush` 本来是最有希望的路：它绕开了点击、绕开了 BlockActorData，
直接从「结构模板」这一层把 NBT 塞进去。Fatalder 用它成功过。

但这条租赁服不吃这套。

## 仍然可行的唯一做法

```
手工做模板 -> /structure save -> /structure load 复制

为什么这个行：save 是服务端从「真实世界」里抓，抓出来的是它自己认的数据；
load 摆回去也是它自己的数据。全程不需要我们构造 NBT。
```

已验证过：`/structure save` 保存带文字的告示牌，raw 353~365 字节
（空告示牌只有 39 字节），说明文字确实被完整保存了。

**所以需要你手工做的**：

```
. 一个箱子，装上 4 种改名物品 + 7 种附魔组合
. 一块告示牌，写上目标文字（20 种）
在游戏里放好、放对，告诉我坐标，我用 structure save 存成模板，
再批量 load 到 5636 / 657 / 45 个目标位置
```

## 三条通道的最终结论

| 通道 | 结果 | 证据 |
|---|---|---|
| `BlockActorData` 写文本 | 失败 被清空 | 十维度验证，文本/TextOwner/FilteredText 全置空 |
| 点击开容器/铁砧（StartItemUseOn） | 失败 直接断连 | `openctr` 实测，身边 1 格也断 |
| `structpush`（结构模板写入） | 失败 命令成功但内容不落地 | 上面这轮 |
| `replaceitem` 带 NBT | 失败 一律 fail | 第 7 参数非空就拒 |
| **`/structure save` + `/structure load`** | 完成 可行 | 能完整保留文字与容器物品 |