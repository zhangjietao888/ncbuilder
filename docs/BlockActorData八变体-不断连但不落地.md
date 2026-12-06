
# BlockActorData 八变体实测：不断连，但文本静默丢弃（2026-12-06）

## 重要修正

之前记的「发 BlockActorData 会断连」是**误判** —— 断连是它前面那次点击造成的。
这次把两者分开测，结论反过来了。

## 八个变体全部存活

每个变体单独开会话，先 `/setblock` 一个 birch_standing_sign，再发 BlockActorData：

```
nc> signvar 25800 130 25800 V0 0
  发变体 0 到 (25800,130,25800)，字段 1 个
    FrontText            map[Text:V0]
  ✔ 发完连接还活着
```

| 变体 | 内容 | 结果 |
|---|---|---|
| 0 | 极简 `{"FrontText":{"Text":"x"}}` | 存活 ✔ |
| 1 | 完整新格式（Text/FilteredText/SignTextColor/IgnoreLighting/PersistFormatting/TextOwner/HideGlowOutline + BackText + IsWaxed） | 存活 ✔ |
| 2 | 旧格式 `{"Text":"x","SignTextColor":...,"IgnoreLighting":0}` | 存活 ✔ |
| 3 | 极简 + IsWaxed=1 | 存活 ✔ |
| 4 | 只有 FrontText.Text | 存活 ✔ |
| 5 | 极简 + x/y/z/id | 存活 ✔ |
| 6 | 完整 + LockedForEditingBy(int64 1) | 存活 ✔ |
| 7 | 完整去 FilteredText | 存活 ✔ |

**八个全活。BlockActorData 这个包本身不会导致断连。**

## 但文本一个都没落地

导出验证（变体 0 与变体 1 各跑一次）：

```
(12,2,12) kind=sign name=minecraft:birch_standing_sign["ground_sign_direction"=8] raw=39 字节
```

**raw=39 字节 = 空告示牌**（对照：带文字的告示牌 raw 353~365 字节）。

所以服务端的行为是：

```
收下 BlockActorData
  → 不报错
  → 不断连
  → 不写文本
  → 静默丢弃
```

## 闭环死在哪

```
BlockActorData 想让文本生效，必须处在一个「编辑会话」里（服务端发过 OpenSign）
    ↑
OpenSign 只能靠点击方块拿到
    ↑
点击要发 PlayerAction(StartItemUseOn) / PlayerAuthInput
    ↑
这两个包一发包就断连（实测十几轮，身边 1 格也断）
    ↑
拿不到 OpenSign
```

**这是一个闭环，环环都堵。**
prism 的 `(*Sign).Make` 也是先 `ClickBlock` 再发 BlockActorData —— 它在本服同样会死在 ClickBlock 那一步。

## 附带发现（有价值）

`NC_CLICK_TXN_ONLY=1`：点击时**只发 InventoryTransaction**（照 prism 的 bot_click.go），
**不发 StartItemUseOn / PlayerAuthInput / StopItemUseOn**。

实测这个形状**没有立即断连** —— 比原来温和。
虽然它拿不到 OpenSign，但至少说明 InventoryTransaction 是安全的，
可以放心用在别的地方（比如容器操作）。

## 归档命令

```
signvar <x> <y> <z> <文字> <变体 0-7>     逐个试 BlockActorData 形状
signprism <x> <y> <z> <文字> [目标方块]   复刻 prism 的 8 步流程
环境变量：
  NC_CLICK_TXN_ONLY=1   点击只发 InventoryTransaction
```