# 文档

这些是开发过程中留下的实验记录和结论。按主题排一下，方便查。

## 导入算法

```
导入算法推导.md                    为什么按 64x64 中点切、为什么要两阶段
导入速度优化.md                    命令速率与块速率两道闸的定位过程
导入清理掉落物.md                  导入期间定时清 kill @e[type=item]
load与load1的差异-实测记录.md       新旧两套算法在同一份建筑上的对照
```

## 导出

```
导出-mcworld.md                    抓取流程与 mcworld 格式布局
导出界面.md                        进度显示与 gamerule 处理
```

## NBT 与交互

这几篇是一条线，从"能写"到"确认写不进去"：

```
交互链路-告示牌与容器.md             写 NBT 的四条通道，各自结果
告示牌文本被服务端过滤-逐字节证据.md   服务端返回的 353 字节里哪些字段被改了
BlockActorData八变体-不断连但不落地.md 八种 NBT 形状全都不断连，但文本一律被丢
B方案实测-交互包被拒.md              StartItemUseOn 一发包就断连
结构通道实测-structpush无效.md       结构模板通道的边界
告示牌NBT规范化.md                  颜色归一与新旧格式兼容（internal/signnbt）
```

## 协议层

```
网易AuthInput线格式.md              PlayerAuthInput 的字段布局
静态分析-PlayerAuthInput与flooding.md  ARM64 上的静态分析结论
完整包对照.md                      官方客户端与 nc 的收发包对照
gophertunnel-交互接口.md            gophertunnel 里与玩家交互相关的接口清单
```

## 进服与连接

```
租赁服密码.md                      world-enter 的密码校验（明文 JSON）
断线检测.md                        看门狗、静默判定、自动续导
启动询问.md                        启动时问"进上次的服"和"续上次的任务"
风控与封禁-反作弊上报.md             网易的反作弊上报接口抓包
```

## 参考实现

```
prism的实现架构.md                  prism 工具箱的三层结构
prism的NBT方案-反编译结论.md         它的 nbt_assigner 怎么组织
prism告示牌方案-本服不可用.md        同一套方案换到本服的结果
源码对比-prism告示牌方案.md          flowers-for-machines 的 sign.go 与 nc 的差异
dev-api-魔法指令.md                网易开发者文档里的魔法指令接口
```

## 其它

```
使用说明.md                        nc.exe 的命令与参数
磁盘占用与清理.md                   项目用到的磁盘空间
```

## 说明

里面有几处结论后来被推翻了，比如"cmp 0x90 的 12 处是包分发器"，
实际是字节模式误命中。被推翻的地方都在原文标注了，没有删掉，
因为走过哪些弯路比结论本身更能说明问题。
