# 网易 PlayerAuthInput 线格式（本轮关键修复）

## 问题
任何 `PlayerAuthInput` 发出去，服务端立刻 `reason=180(0xb4)` 踢线。
实测隔离：只发 InventoryTransaction -> 不断线；只发 AuthInput -> 踢。说明是 AuthInput 的编码不对。

## 真因
nc 原来用的 gophertunnel 布局（定长 bitset + InteractPitch/InteractYaw + CameraOrientation/RawMoveVector）
与网易版不一致。对照 PhoenixBuilder / Fatalder 的实现，网易版是：

`
Float32 Pitch, Float32 Yaw, Vec3 Position, Vec2 MoveVector, Float32 HeadYaw,
Varuint64 InputData,          <- 不是 65 位 bitset
Varuint32 InputMode, PlayMode, InteractionModel,
Varuint64 Tick, Vec3 Delta,
Bool Unknown3,                <- 网易私有
[InputFlagPerformItemInteraction] PlayerInventoryAction ItemInteractionData
[InputFlagPerformItemStackRequest] ItemStackRequest
[InputFlagPerformBlockActions] BlockActions
[InputFlagClientPredictedVehicle] Vec2 VehicleRotation, Varint64 ClientPredictedVehicle
Vec2 AnalogueMoveVector,
Bool Unknown5, Float32 Unknown1, Float32 Unknown2, Bool Unknown4, Bool Unknown6, ByteFloat Unknown7   <- 网易私有
`

## 改动
- `third_party/gophertunnel/minecraft/protocol/bitset.go` 加 `Bitset.Uint64()`
- `third_party/gophertunnel/minecraft/protocol/packet/player_auth_input.go`
  - 结构补 `Unknown1..7`
  - `Marshal` 改成上面的网易布局

## 效果
修复前：任何 AuthInput -> 180 踢线
修复后：AuthInput 被接受、连接保持、点击能送达（服务端回 UpdateBlock / BlockActorData / InventoryContent）

## 尚未解决
服务端收到点击后不执行动作：不发 `OpenSign`（告示牌）、不发 `ContainerOpen`（箱子）。
下一步怀疑与登录方式有关：Fatalder 通过 FunAuth（Bunker）登录并在 `SyncUsingMod` 里带 `botComponent`，
nc 是直连登录、botComponent 为空。
