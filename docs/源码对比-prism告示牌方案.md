
# 源码级对比：prism 的告示牌方案 vs nc（2026-12-06）

从 `fabeck4112/flowers-for-machines`（GitHub，555 个 go 文件 / 45,066 行）读到真实实现。

## prism 的流程（nbt_assigner/nbt_block/sign.go）

```go
func (s *Sign) Make() error {
    helperSignBlock := "minecraft:cherry_wall_sign"      // (1) 辅助方块是告示牌自己
    helperBlockStates := `["facing_direction"=4]`

    s.replaceitem("minecraft:air", false)                // (2) 清手（防蜜脾误触）
    SetBlock(center, "minecraft:air", "[]")              // (3) 清位
    SetBlock(center, helperSignBlock, helperBlockStates) // (4) 直接放辅助告示牌

    if 有文字 {
        CanReachOrMove(center)                           // (5) 走到可触及范围
        api.BotClick().ClickBlock(blockAction)           // (6) 点它
        nbtMap := map[string]any{"FrontText": map[string]any{"Text": "..."}}   // (7) 极简！
        WritePacket(&packet.BlockActorData{Position: center, NBTData: nbtMap})
    }
    // 染色 / 发光 / 涂蜡（用染料、发光墨囊、蜜脾点击）
    SetBlock(center, 目标方块, 目标状态)                  // (8) 最后覆写类型
}
```

### 它的 ClickBlock 只发一个包（game_control/game_interface/bot_click.go）

```go
b.r.WritePacket(&packet.InventoryTransaction{
    TransactionData: &protocol.UseItemTransactionData{
        ActionType:     protocol.UseItemActionClickBlock,
        BlockPosition:  request.BlockPos,
        BlockFace:      blockFace,
        HotBarSlot:     int32(request.HotbarSlotID),
        HeldItem:       *item,
        Position:       position,
        BlockRuntimeID: blockRuntimeID,
    },
})
```

没有 PlayerAction(StartItemUseOn)，没有 PlayerAuthInput，没有 StopItemUseOn。

### nc 原来的点击（internal/dial/signedit.go）

```go
(2) PlayerAction(StartItemUseOn)        <- 断在这
(3) sendAuthTick(PlayerAuthInput)       <- 也断
(4) InventoryTransaction                <- prism 只有这一步
(5) PlayerAction(StopItemUseOn)
```

## 按源码复刻后实测

加了 `signprism` 命令（完整复刻 prism 的 8 步）+ `NC_CLICK_TXN_ONLY=1`（只发 InventoryTransaction）。

```
nc> signprism 25700 130 25700 永恒测试2
  (1) 清空 (25700,130,25700)
  (2) 放辅助告示牌 minecraft:cherry_wall_sign
  (3) 点击辅助告示牌（用 NC_CLICK_NAME 跳过抓取）        <- 没立刻断
  (4) 发极简 BlockActorData（只写 FrontText.Text）
  失败 发 BlockActorData 失败：write packet ... context canceled
  失败 连接已断开
```

**进步**：点击那一步（`NC_CLICK_TXN_ONLY`）没有立即断连 --
说明 InventoryTransaction 这个形状本身比 StartItemUseOn / PlayerAuthInput 温和。

**但**：紧接着发 `BlockActorData` 时连接已断。

## 结论

```
这条租赁服对 BlockActorData 的处理，比"清洗文本"更严格：
不是把你写的字清空，而是直接把连接掐掉。

所以 prism 的三点差异（辅助告示牌 / 直接放置 / 极简 NBT）都复刻了，
最后一步仍然过不去。
```

## 源码里还确认的几件事

```
(1) nbt_parser/block/sign.go 兼容新旧两种格式：
   有 IsWaxed -> 新格式（FrontText/BackText）
   没有       -> 旧格式（SignText 直接在根上）

(2) 颜色归一化：SearchForBestColor 把任意 RGB 映射到最近的染料色，
   空文本时强制 IgnoreLighting=0、SignTextColor=黑

(3) nbt_parser/hash 用 StableBytes 做去重：
   FrontText.Text + Color + IgnoreLighting + BackText.Text + ... + IsWaxed
```

## 新增命令

```
signprism <x> <y> <z> <文字> [目标方块名]
   完整复刻 prism 的 8 步告示牌写入

环境变量：
   NC_CLICK_TXN_ONLY=1   点击只发 InventoryTransaction（照 prism）
   NC_NO_AIM=1           跳过对准/传送
```