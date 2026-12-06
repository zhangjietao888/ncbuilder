
# B 方案实测结果：本服禁止交互包（2026-12-06）

## 做了什么

按 prism 的 `nbt_console` 思路，加了一个 `openctr` 命令直接实测：

```
openctr <x> <y> <z> [方块名]
  内部调 dial.OpenContainerByName()：
    startPositionSync -> clearHand -> clickAt(按下->StartItemUseOn->抬起) -> 等 ContainerOpen
```

## 结果：服务端直接断连

在机器人身边 1 格放箱子和铁砧，然后点：

```
nc> openctr 25121 130 25120 minecraft:chest
  尝试打开 (25121,130,25120) 的 minecraft:chest ...
  失败 打不开：发 StartItemUseOn 失败: write packet ... （连接被服务端断开）

nc> openctr 25119 130 25120 minecraft:anvil
  尝试打开 (25119,130,25120) 的 minecraft:anvil ...
  失败 打不开：连接已断开（耗时 0s）
```

**注意距离**：箱子就在机器人旁边 1 格，仍然断。
所以不是"位置太远""视线不对""手持物品"这些问题--
是 `StartItemUseOn`（PlayerAction 交互）这个包本身会被服务端掐掉。

## 和 prism 的对比

prism 的链路（`libprism.so` 里 `nbt_assigner/nbt_console`）：

```
FindOrGenerateNewAnvil      找/造铁砧
ContainerOpen/Close         打开容器（靠真实点击）
ItemStackRequest            Take/Place/CraftRecipeOptional 操作物品
CraftRecipeOptional         FilterStrings = [新名字]（铁砧输入框文字）
```

**这套 nc 里其实也完整实现了**：

```
internal\dial\containerfill.go   OpenContainer / FillContainer / ItemStackRequest 基础件
cmd\anvil\main.go                铁砧改名完整流程（注释里写明"已在本服跑通过这条链路"）
```

但 `blocknbt.go` 里默认走 replaceitem，注释写着原因：

```
// 默认走 replaceitem：FillContainer 需要真实点击开容器，
// 而当前服务端对点击不响应（还会把连接搞断），导入会被卡死。
// 想试正规链路时设 NC_CONTAINER_LEGIT=1。
```

这次实测把「还会把连接搞断」这句注释验证了一遍。

## 结论

```
(1) 改名（铁砧）   -> 本服走不通：StartItemUseOn 一发包就被断
(2) 告示牌（点开编辑器） -> 同一原因，走不通
(3) 附魔           -> /enchant @s <附魔名> <等级> 可用（已实测）
(4) 容器物品       -> replaceitem 可用（8850/8850 已达标）
```

不是 nc 不会做，是这条租赁服拒绝交互类上行包。
prism 的那套方案换到这条服上，同样会在点击那一步被断。

## 还能走的唯一路

```
/structure save + /structure load 搬「带 NBT 的模板」
  . 之前验证过：结构能完整保留容器物品（27 件带 tag）和告示牌文字
  . 需要你手工做一份模板：一个带改名物品的箱子 / 一块写了字的告示牌
  . 机器人用 structure load 复制到所有目标位置
```

这是绕过交互的唯一确定可行的办法。