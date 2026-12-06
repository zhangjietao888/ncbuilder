
# prism 的告示牌方案：本服用不了（2026-12-06 实测）

## 它的方案长什么样

从 `libprism.so` 里挖出来的告示牌相关符号：

```
nbt_assigner/nbt_block/Sign                     告示牌处理器
  (*Sign).Make                                  制造（放置 + 写 NBT）
  (*Sign).replaceitem                           给它准备物品
  Sign.Offset                                   位置偏移
nbt_assigner/nbt_block.placeNBTBlock            通用「放置 + 写 NBT」
bot-apk/building.normalizeSignNBT               规范化告示牌 NBT（补全字段）

nbt_parser/block.SignNBT / SignText             解析侧
```

命令模板（二进制里的原样）：

```
replaceitem entity %s %s %d %s %d %d %s         <- 给玩家快捷栏放物品
replaceitem block %d %d %d slot.container %d %s %d %d %s
```

## 三道门，本服全关

### (1) replaceitem 带 NBT -> 被拒

实测（本服，OP 账号）：

```
[fail] replaceitem entity @s slot.hotbar 0 standing_sign 1 0 {"FrontText":{"Text":"测试文字"}}
[fail] replaceitem entity @s slot.hotbar 1 standing_sign 1 0 {"BlockEntityTag":{"FrontText":{"Text":"测试2"}}}
[fail] replaceitem entity @s slot.hotbar 2 diamond_sword 1 0 {"display":{"Name":"名字3"}}
已用钻石剑个1替换了...第3个槽位                     <- 不带 NBT 就成功
```

第 7 个参数（NBT）只要非空就 fail。 prism 模板里那个 `%s` 在本服只能传空串。

### (2) BlockActorData 写文本 -> 被清空

这条我们做过完整的十维度验证（见 `告示牌文本被服务端过滤-逐字节证据.md`）：

```
服务端原样保留：x/y/z/id/isMovable/LockedForEditingBy
服务端置空：    FrontText.Text / BackText.Text / TextOwner / FilteredText
服务端改写：    SignTextColor -> 默认黑
```

prism 的 `placeNBTBlock` 最后一步也是发 BlockActorData，所以同样会被清。

### (3) 点开编辑器（OpenSign）-> 拿不到，且断连

```
ClickBlock -> 服务端从不回 OpenSign
StartItemUseOn（开容器/铁砧用的那个）-> 直接断连
```

实测（机器人身边 1 格放箱子）：

```
nc> openctr 25121 130 25120 minecraft:chest
  失败 打不开：发 StartItemUseOn 失败: write packet ...（连接被服务端断开）
```

## 结论

```
prism 的告示牌方案在本服用不了。
不是实现问题 -- 它依赖的三条通道（replaceitem NBT / BlockActorData 文本 / OpenSign）
这条租赁服全关。

把 prism 的二进制原样搬过来，一样的结果。
```

## 唯一还能走的

```
/structure save + /structure load
  . 已验证：结构能完整保留告示牌文字（raw 353~365 字节 vs 空牌 39 字节）
  . 需要手工做模板（20 种文字），机器人批量复制
  . prism 的 StructureBackup 底下也是这两条命令
```