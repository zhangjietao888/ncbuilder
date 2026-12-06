# PlayerAuthInput / 告示牌 NBT -- 静态分析结论（ARM64 内核）

分析对象：`base.apk` -> `lib/arm64-v8a/libminecraftpe.so`（308.6 MB，网易内核，ARM64）

## 一、为什么查这个 APK

用户提供的这个 APK 是「国际版本体 + 可连网易服务器」的客户端。目的是确认里面有没有
能改善 NBT 写入 / 告示牌文本的线索。

## 二、查到的三件事

### 1. dex 层没有 NBT 代码

9 个 `classes*.dex`（33 MB）字符串扫描：
`BlockActorData / SignTextColor / FrontText / TextOwner / serializeNbt` 命中 **0 条**。
NBT 与协议全部在 native 层。

### 2. 内核里的包几乎全是标准 Bedrock

`*Packet` 类名共 274 个，网易专属只有 **1 个**：`NeteaseJsonPacket`（即我们已知的 203 号包）。

-> 说明网易服务器接受标准 `BlockActorData` / `PlayerAuthInput`，
所谓"会话类型不允许这些包"并不成立；问题在别处（见第四节）。

### 3. 告示牌字段与我们抓包完全一致

```
SignTextColor / FrontText / BackText / TextOwner / FilteredText
IsWaxed / PersistFormatting / LockedForEditingBy / HideGlowOutline / IgnoreLighting
```

## 三、PlayerAuthInput 字段布局：两个平台交叉验证一致

### 定位方法

`Validate PlayerAuthInputPacket::mPos` 等字符串（共 11 个字段名）位于 VA `0x293e1d4` 等，
用 ADRP+ADD 引用扫描（RX 段 7438 万条指令）定位到唯一引用点：

```
0adc9e30  mrs  x20, tpidr_el0
0adc9e34  mov  x19, x0              <- x19 = packet this
0adc9e38  adrp x1, #0x2b84000
0adc9e3c  add  x1, x1, #0x1db       <- "Validate ...::mRot"
0adc9e44  add  x0, x0, #0x2c        <- mRot @ +0x2c
0adc9e54  adrp x1, #0x293e000
0adc9e58  add  x1, x1, #0x1d4       <- "Validate ...::mPos"
0adc9e5c  add  x0, x19, #0x34       <- mPos @ +0x34
0adc9e68  ldr  s0, [x19, #0x40]     <- float 字段（mYHeadRot）
0adc9e84  add  x0, x19, #0x44       <- mPosDelta
0adc9e98  add  x0, x19, #0x60       <- mVehicleRot
0adc9eac  add  x0, x19, #0x68       <- mAnalogMoveVector
0adc9ec0  add  x0, x19, #0x70       <- mMove
0adc9ed4  add  x0, x19, #0x78       <- mInteractRotation
0adc9ee8  add  x0, x19, #0x8c       <- mRawMoveVector
0adc9ef4  ldr  x8, [x19, #0xc0]     <- 可选指针（mItemUseTransaction）
```

### 与 x64 桌面客户端（Ghidra）对比

| 字段 | ARM64 | x64 | 差 |
|---|---|---|---|
| mRot | 0x2c | 0x30 | 4 |
| mPos | 0x34 | 0x38 | 4 |
| mYHeadRot (float) | 0x40 | 0x44 | 4 |
| mPosDelta | 0x44 | 0x48 | 4 |
| mVehicleRot | 0x60 | 0x64 | 4 |
| mAnalogMoveVector | 0x68 | 0x6c | 4 |
| mMove | 0x70 | 0x74 | 4 |
| mInteractRotation | 0x78 | 0x7c | 4 |
| mRawMoveVector | 0x8c | 0x90 | 4 |
| mItemUseTransaction | 0xc0 | 0xc0 | 0 |

整体恒定差 4 字节，顺序完全一致。 说明：
- 我们对 nc 的字段顺序/偏移判断是正确的
- **断链不是结构布局问题**

## 四、真正的原因线索：flooding

内核字符串表里直接写着：

```
kickPlayerDueToFlooding
%s has been kicked for flooding the chat (via command)
ChatFloodingActionTaken
Connection::DisconnectFailReason
ServerNetworkHandler::disconnectClientWithMessage(... DisconnectFailReason ...)
```

实测断开包里 `reason=180 (0xb4)`、`message=""`、载荷 `b4 01 00 00 00` --
180 超出官方码表，属于网易自定义，且与 flooding 同族。

这解释了全部现象：

| 现象 | 解释 |
|---|---|
| 导入跑到十几/几十片必断 | 命令条数累积超过 flooding 阈值 |
| 降速 + 片间 400ms 后能多撑 20~40 片 | 命令峰值被摊平 |
| 357 万块「报告完成」但只落地 268 万 | 超阈值命令被静默丢弃（fire-and-forget 记账） |
| 点告示牌在对准阶段就被断 | 对准前的 tp/姿态调整本身也在消耗命令配额 |

### 已据此落地的改动

```
cmd/a/cmdspeed.go（新增）
  命令速率独立成一道闸：默认 300 条/秒，NC_LOAD1_MAX_CPS 可调（<=0 关闭）
cmd/a/load1.go
  blockLimiter 增加 cmdRate/cmdNext/waitCmd()
  发命令前：先 waitCmd() 再 wait(blocks)
  起速时打印「命令速率上限 N 条/秒」
cmd/a/rate.go
  每 8 片刷新块速率时一并刷新命令速率
```

## 五、还没做的（收益递减）

找 `PlayerAuthInputPacket::_write` 确认序列化顺序。已尝试：
- validate 的 vtable 槽位找到（0x10892e0），但邻居全是桩函数（cereal TypeSchema 注册表，不是虚表）
- 该 so 无完整符号表，_write 需要更长的定位链

鉴于字段顺序已双重验证一致，继续挖 _write 优先级应排在
「用命令速率限速实测导入落地率」之后。

## 六、账号状态

2026-12-05 06:35 起，登录返回：

```
pe-authentication 没给 uid/token: 您已被禁止登录游戏，如有问题请联系官方客服
```

按操作密度推测与夜间连续大流量导入（累计上千万块 + 数十次重连）相关。
解封后再验证功能，期间不要反复重试登录。
