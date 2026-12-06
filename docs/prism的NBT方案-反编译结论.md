
# prism 工具箱的 NBT 方案（反编译结论）

APK：`prism工具箱_1.0.5-beta.11.apk`（39.79 MB）
结构：`classes.dex` 3.66 MB（只有 UI/WebView）+ `libprism.so` **36.96 MB**（全部逻辑）

## 一、它用的是开源库

```
github.com/OmineDev/flowers-for-machines
```

Go 写的基岩协议库，编译进 `libprism.so`。源码路径全部泄露（670 个 .go 文件名）。
这意味着方案是公开的，不是黑魔法。

## 二、核心模块：nbt_assigner

```
nbt_assigner/
+-- nbt_console/              <- 关键：模拟玩家的"操作台"
|     find_block_basic.go     找方块
|     find_block_advance.go
|     inventory_slot.go       物品槽位
|     open_container.go       打开容器
|     can_reach_or_move.go    距离/移动判断
+-- block_helper/
|     air.go / anvil.go / loom.go / container.go / complex_block.go
+-- nbt_block/
|     sign.go                 告示牌
|     container.go / brewing_stand.go / command_block.go
|     banner.go / lectern.go / jukebox.go / frame.go / crafter.go
+-- nbt_item/
|     banner.go / book.go / shield.go
+-- nbt_cache/                容器与方块的缓存
+-- utils/
      item_transition.go      物品转移
      spawn_empty_block.go    放空方块
```

### Console 的能力（符号里看得很清楚）

```
FindAir / FindAnvil / FindLoom          找空气、铁砧、织布机
FindSpaceToPlaceNewBlock                找放新方块的空位
FindOrGenerateNewAnvil                  找不到铁砧就现造一个
UseInventorySlot / UseHelperBlock       使用槽位 / 辅助方块
ChangeAndUpdateHotbarSlotID             切换快捷栏
BlockPosByIndex / NearBlockPosByOffset  按索引算坐标
CanReachOrMove                          距离判断
```

## 三、方案的本质：不写 NBT，而是"演一遍玩家操作"

用到的包（32 种交互相关）：

```
ContainerOpen / ContainerClose      打开/关闭容器（建立会话）
InventoryTransaction                物品操作
InventorySlot / InventoryContent    槽位读写
BlockActorData                      NBT（最后一步）
AnvilDamage / Interact              铁砧 / 交互
CommandRequest / CommandOutput      命令
```

**流程推测**：

```
改名   机器人先 FindOrGenerateNewAnvil 造一个铁砧
       -> ContainerOpen 打开铁砧界面
       -> 把物品放进输入槽
       -> 填名字
       -> 从输出槽取回（此时物品已带 custom_name）
告示牌 放告示牌 -> 点它拿到 OpenSign -> 填文本 -> 发 BlockActorData
附魔   实测命令可用：/enchant @s <enchantmentName> <level>
```

## 四、我们卡在哪 / 能借鉴什么

| 项目 | 我们的状态 | prism 的做法 |
|---|---|---|
| 附魔 | 直接命令 + components 失败 | `/enchant @s sharpness 5` 可用（已实测通过） |
| 改名 | `give ... custom_name` 失败 | 走**铁砧**，靠 ContainerOpen 建会话 |
| 告示牌 | ClickBlock 拿不到 OpenSign | 走 `nbt_block/sign.go` + open_container |
| 关键差异 | 我们发交互包被静默拒绝 | 它先建「操作台」：在机器人身边固定位置放辅助方块，距离全在 2~3 格内 |

**最重要的差异**：prism 的 Console 把所有操作都安排在自己身边 2~3 格，
而我们是"tp 到目标方块旁边直接点"--服务端对这两种的判定不一样。

## 五、立即可用的结论

```
(1) 附魔 657 件 -> 可以用 /enchant，不用 NBT
   实测：/enchant @s sharpness 5  -> 「已将魔咒应用于...的物品上」
   注意：必须用附魔名（sharpness），数字 ID（9）会 fail

(2) 改名 / 告示牌 -> 需要「打开容器/铁砧的会话」
   下一步应该照 Console 的思路做：在机器人附近固定位置放辅助方块，
   ContainerOpen 打开 -> 操作 -> 关闭。而不是 tp 到远处点方块。

(3) 服务端不是「禁止写 NBT」，是「只认交互会话里产生的 NBT」
   -- 这解释了为什么 BlockActorData 里的文本会被清空，
      而铁砧里改的名、告示牌编辑器里打的字能留下。
```