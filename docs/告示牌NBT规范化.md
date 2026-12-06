
# 告示牌 NBT 规范化（v5.6）

从 flowers-for-machines 的 `nbt_parser/block/sign.go` + `utils/color.go` 移植。

## 为什么需要

服务端会把 `SignTextColor` **归一成最近的染料色**。源文件里写纯红 `(255,0,0)`，
导出回来变成红色染料 `(176,46,38)` -- 直接按 int32 比会误报「不同」。

以前的 `nbtdiff` / `signlist` 只看文字，不看颜色，所以这个问题一直没暴露，
但只要开始比颜色就会误判。

## 新增 internal/signnbt

```
16 种染料色表      DyePalette（顺序与游戏内染料一致）
颜色距离          ColorDistance（欧几里得平方，和源码一致）
最近染料          NearestDye / DyeIndex
RGBA 编解码        DecodeRGBA / EncodeRGBA
单面解析          ParseSide（兼容新旧两种格式）
比对              SameSide / DiffSide（可选「只比文字」「忽略颜色」「忽略发光」）
```

### 新旧格式兼容（照源码 Parse 的逻辑）

```
根上有 IsWaxed  -> 新格式：FrontText / BackText / IsWaxed
根上没 IsWaxed  -> 旧格式：Text / SignTextColor / IgnoreLighting 直接挂根上
```

### 空文本重置（照源码行为）

```
某一面文字为空时：IgnoreLighting 强制 0，SignTextColor 强制黑
```

## 接进去的地方

### signlist：多两列颜色

```
1  22 2 3  正面=""     背面=""   正面色=-  背面色=-   cherry_standing_sign
2  23 2 3  正面="永恒"  背面="爱"  正面色=3  背面色=3   birch_standing_sign
3  24 2 3  正面="爱"   背面=""   正面色=8  背面色=-   oak_hanging_sign
6  27 2 3  正面="永恒"  背面="[..."  正面色=2  背面色=3   bamboo_standing_sign
```

颜色编号：3=黑色 8=黄绿色 2=灰色 1=淡灰色（对应 DyePalette 下标）

### nbtdiff：signSide 改走 signnbt

```go
func signSide(m map[string]any, side string) string {
    if m == nil { return "" }
    return signnbt.ParseSide(m, side).Text
}
```

行为不变（还是只比文字），但解析逻辑统一了，以后要比颜色直接加选项。

## 测试

```
6 个单元测试全过：
  TestNearestDye                  纯红->红色、纯白->白色、纯绿->黄绿色
  TestDecodeEncodeRoundtrip       RGBA 编解码往返
  TestParseSideNewFormat          新格式 + 空文本重置
  TestParseSideLegacyFormat       旧格式
  TestSameSideTextOnly            只比文字 vs 比颜色
  TestColorNormalizationHidesRawDiff  (255,0,0) 与 (176,46,38) 归一后视为相同
```

真实数据验证：

```
signlist sample5.mcworld 0 0 0
  -> 103 块告示牌，45 块带文字，颜色列正常输出

nbtdiff -src sample5 -dst sample5
  -> 告示牌总数 103 / 配对成功 103 / 带文字 45
  -> 物品 8850 / 带名 2092 / 带附魔 657（全部一致）
```