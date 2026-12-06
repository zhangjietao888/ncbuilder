# MC 中国版开发者接口 · 魔法指令相关

> 调研对象：网易《我的世界》中国版开发者官网 <https://mc.163.com/m/dev/>
> 调研方式：HTTP 抓取 + 正文抽取（无登录、无 JS 执行）
> 抓取时间：2026-11-30（文档站自身标注的最新版本为 ModSDK 3.10 / 2026.9.23）
> 说明：本文所有接口描述均来自官方文档原文；凡标「未找到」的条目均确认过相关页面确实没有该内容，未做补全或猜测。

---

## 一、文档入口与目录结构（附 URL）

### 1.1 移动版首页（任务指定入口）

| 项 | 内容 |
|---|---|
| URL | <https://mc.163.com/m/dev/> |
| HTTP | 200 |
| 性质 | 营销页（创造者计划介绍），本身不含接口内容 |
| 页脚文档入口 | `newsList.html`（新闻与活动）、`guide.html`（开发指南）、`course.html`（教学课程）、`apidocs.html`（API文档）、`help.html`（帮助中心） |
| 开发者平台 | <https://mcdev.webapp.163.com/#/login>（需登录，抓取只到登录页壳） |

### 1.2 API 文档页 —— 静态抓取为空壳

| 项 | 内容 |
|---|---|
| URL | <https://mc.163.com/m/dev/apidocs.html> |
| HTTP | 200 |
| 实抓内容 | 仅有标题「模组API文档」「概述」两个词，正文由 JS 渲染，**无目录、无接口列表** |

所以真正的接口文档不在 `/m/dev/` 这一支，而在下面两支：

### 1.3 现役文档站（推荐，结构化、可静态抓取）

**根入口：<https://mc.163.com/newdev/docs/>** （HTTP 200，有完整导航）

顶层导航（原文）：

| 导航 | URL |
|---|---|
| API 速查 | <https://mc.163.com/newdev/docs/api/sucha.html> |
| 概述 | <https://mc.163.com/newdev/docs/api/gaishu.html> |
| ModAPI → 接口（索引表） | <https://mc.163.com/newdev/docs/api/jiekou/api-suoyinbiao.html> |
| ModAPI → 事件 | <https://mc.163.com/newdev/docs/api/shijian.html> |
| ModAPI → 枚举值 | <https://mc.163.com/newdev/docs/api/meijuzhi.html> |
| 更新信息（3.10） | <https://mc.163.com/newdev/docs/api/gengxinxinxi/3.10.html> |
| Apollo | <https://mc.163.com/newdev/docs/api/Apollo.html> |
| PresetAPI | <https://mc.163.com/newdev/docs/api/PresetAPI.html> |
| ShaderSDK | <https://mc.163.com/newdev/docs/api/ShaderSDK/gaishu.html> |

路径规律：新版站点**接口页 = 拼音路径**（如 `jiekou/shijie/zhiling.html`、`jiekou/shiti/mofazhiling.html`），**指南页保留中文路径**（URL 编码），同时也提供纯拼音别名（例如 `mcguide/20-wanfakaifa/15-zidingyiyouxineirong/9-zidingyizhiling.html` 与中文路径版内容一致）。

### 1.4 与「指令 / 聊天」直接相关的文档节点

| 文档 | URL | 用途 |
|---|---|---|
| **魔法指令功能**（开发指南） | <https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/13-%E6%A8%A1%E7%BB%84SDK%E7%BC%96%E7%A8%8B/12-%E9%AD%94%E6%B3%95%E6%8C%87%E4%BB%A4%E5%8A%9F%E8%83%BD.html> | **本次最核心的一页**，见第五节 |
| 自定义指令（开发指南） | <https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/15-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%B8%B8%E6%88%8F%E5%86%85%E5%AE%B9/9-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%8C%87%E4%BB%A4.html> | `netease_commands` JSON 注册 + 事件用法 |
| 自定义指令（旧站同页，内容一致） | <https://mc.163.com/dev/mcmanual/mc-dev/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/15-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%B8%B8%E6%88%8F%E5%86%85%E5%AE%B9/9-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%8C%87%E4%BB%A4.html> | HTTP 200，207KB，正文完整 |
| 接口 · 世界 · **指令** | <https://mc.163.com/newdev/docs/api/jiekou/shijie/zhiling.html> | `CommandCompServer` 全部接口 |
| 接口 · 实体 · **魔法指令** | <https://mc.163.com/newdev/docs/api/jiekou/shiti/mofazhiling.html> | `AiCommandComponentServer` |
| 接口 · 世界 · 消息 | <https://mc.163.com/newdev/docs/api/jiekou/shijie/xiaoxi.html> | `MsgComponentServer` 聊天发包 |
| 接口 · 实体 · 官方聊天扩展 | <https://mc.163.com/newdev/docs/api/jiekou/shiti/guanfangliaotiankuozhan.html> | `ChatExtensionComponentServer` |
| 事件 · 世界（指令/聊天事件都在这里） | <https://mc.163.com/newdev/docs/api/shijian/shijie.html> | 见第四节 |
| 事件 · UI | <https://mc.163.com/newdev/docs/api/shijian/UI.html> | `PlayerChatButtonClickClientEvent` |
| 事件 · 方块 | <https://mc.163.com/newdev/docs/api/shijian/fangkuai.html> | 命令方块相关事件 |
| 事件索引表 | <https://mc.163.com/newdev/docs/api/shijian/shijiansuoyinbiao.html> | 全量事件名清单 |
| 实验性功能 | <https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/13-%E6%A8%A1%E7%BB%84SDK%E7%BC%96%E7%A8%8B/10-%E5%AE%9E%E9%AA%8C%E6%80%A7%E5%8A%9F%E8%83%BD.html> | 仅一段声明，**未把魔法指令列为实验性功能** |

### 1.5 抓取状态记录

| URL | 状态 | 说明 |
|---|---|---|
| `https://mc.163.com/m/dev/` | 200 | 营销页，可抓 |
| `https://mc.163.com/m/dev/apidocs.html` | 200 | **JS 渲染，正文空壳**，无目录 |
| `https://mc.163.com/newdev/docs/` | 200 | 可用 |
| `https://mc.163.com/newdev/docs/sitemap.xml` | **404** | 文档站无 sitemap |
| `https://mc.163.com/newdev/docs/llms.txt` | **404** | 无 llms.txt |
| `https://mc.163.com/sitemap.xml` | 200 | 站点级 sitemap，只含首页/新闻/社区，**不含文档** |
| `https://mc.163.com/dev/mcmanual/mc-dev/mcdocs/1-ModAPI/...` | 200 | 但所有路径都返回同一个 6802 字节壳页，**旧 ModAPI 路径已失效** |
| `https://mcdev.webapp.163.com/#/login` | 200 | 登录墙，看不到内容管理平台内部 |

---

## 二、自定义指令相关接口

### 2.0 先分清三条链路（官方原文依据）

来自 <https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/15-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%B8%B8%E6%88%8F%E5%86%85%E5%AE%B9/9-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%8C%87%E4%BB%A4.html> 原文：

> 开发者可以通过在行为包中配置json来添加自定义指令。添加的自定义指令支持在聊天栏预览和Tab补全，支持与指令相关的所有事件及接口。
>
> - 开发者需要监听 `CustomCommandTriggerServerEvent`，为自定义指令编写功能。
> - 使用 `SetCommand` 接口可以触发自定义指令。
> - 使用 `GlobalCommandServerEvent` 可以监听所有指令，包括自定义指令。

也就是说中国版有**两套完全不同的「指令」机制**：

1. **原生/自定义指令**（玩家在聊天栏打 `/xxx`，或由 API 代发）→ 走 `netease_commands` JSON + `CustomCommandTriggerServerEvent` + `CommandCompServer`；
2. **魔法指令**（玩家用中文自然语言提示，AI 转成原生指令）→ 走内容管理平台配置 + `Minecraft/aiCommand` 事件通道 + `AiCommandComponentServer` 开关。

### 2.1 自定义指令注册（JSON，非 Python 接口）

**所在模块**：行为包 `behavior/netease_commands/` 目录下的 JSON 文件
**出处**：<https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/15-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%B8%B8%E6%88%8F%E5%86%85%E5%AE%B9/9-%E8%87%AA%E5%AE%9A%E4%B9%89%E6%8C%87%E4%BB%A4.html>

> 在behavior中新建 `netease_commands` 目录。在目录下新建一个json，编写指令的定义。json文件命名推荐为团队名_模组命名空间_指令名称，例如 `craftStudio_customCommandDemo_explode`，文件名应使用英文数字和下划线，不可含有中文和特殊字符。

官方原文示例（`netease_commands/craftStudio_customCommandDemo_customtest2.json`）：

```json
{
  "format_version": "0.0.1",
  "name": "customtest2",
  "description": "测试所有配置默认值的参数",
  "permission_level": "game_directors",
  "args": [
    {"name": "浮点数", "type": "float", "default": 123},
    {"name": "整数", "type": "int", "default": 12},
    {"name": "布尔值", "type":"bool", "default": true},
    {"name": "字符串", "type": "str", "default": "hello"},
    {"name": "目标", "type": "target", "default": "@s"},
    {"name": "位置", "type": "pos", "default": [2.5, 3.0, 4.4]},
    {
      "name": "实体",
      "type": "entity",
      "default": {"entityType": "minecraft:sheep"}
    },{
      "name": "物品",
      "type": "item",
      "default": {"itemName": "minecraft:apple"}
    }
  ]
}
```

顶层键（原文表格）：

| 键 | 类型 | 默认值 | 解释 |
|---|---|---|---|
| `format_version` | str | — | 格式版本，请填写 `0.0.1` |
| `name` | str | — | 指令名称，例如 `gamemode` |
| `description` | str | — | 指令描述，也支持在语言文件（例如 `zh_CN.lang`）中定义 |
| `permission_level` | str | `game_directors` | 权限等级，可选 `game_directors`、`admin`、`host`、`owner`、`any` |
| `args` | list(object) | — | 参数列表，顺序决定输入顺序 |

`permission_level` 各值含义（原文）：`game_directors` 任何操作员都可以运行此命令，包括命令方块；`admin` 任何操作员都可以运行此命令，但命令方块不能；`host` 任何服务器主机都可以运行此命令；`owner` 只有专用服务器可以运行此命令；`any` 任何人都可以运行此命令。

`args` 每项三键（原文）：

| 键 | 类型 | 解释 |
|---|---|---|
| `name` | str | 参数名称，会在输入提示中显示 |
| `type` | str | 参数类型，具体见 `CustomCommandTriggerServerEvent` 事件的备注 |
| `default` | any | 参数默认值，可填写任意json数据格式 |

变体机制（原文）：`args1`、`args2`……`args9` 可额外配置多套参数，**加上原来的 args 最多 10 套**；玩家实际走哪一套，由 `CustomCommandTriggerServerEvent` 的 `variant` 字段给出。

### 2.2 `SetCommand` —— 用代码执行/触发指令（含自定义指令）

| 项 | 内容 |
|---|---|
| 接口名 | `SetCommand` |
| 所在模块 | `mod.server.component.commandCompServer.CommandCompServer` |
| 端 | 服务端 |
| 签名 | `SetCommand(cmdStr, entityId=None, showOutput=False) -> bool` |
| 出处 | <https://mc.163.com/newdev/docs/api/jiekou/shijie/zhiling.html> |

参数（原文）：

| 参数名 | 类型 | 说明 |
|---|---|---|
| `cmdStr` | str | 指令 |
| `entityId` | str | 实体Id：可选，如果不设置，则随机选择玩家 |
| `showOutput` | bool | 是否输出到聊天窗口：可选，默认 False，如果为 True 的话，指令正确时，才会和聊天框输入原生指令一样输出返回信息。只有当该参数为 True 的时候会触发 `OnCommandOutputServerEvent` 与 `OnCommandOutputClientEvent` |

返回值：`bool`，命令是否执行成功。

备注（原文逐条）：

> - `entityId` 为非玩家时，即使 `showOutput` 为 true，也不会输出到聊天窗口，且 `OnCommandOutputClientEvent` 事件不会被触发
> - 极限模式下 需要开启作弊的指令无法调用

官方示例（原文）：

```python
import mod.server.extraServerApi as serverApi
comp = serverApi.GetEngineCompFactory().CreateCommand(levelId)
comp.SetCommand("/tp @p 100 5 100")#传送指令
```

### 2.3 `CommandCompServer` 其余接口（权限等级相关）

出处同上：<https://mc.163.com/newdev/docs/api/jiekou/shijie/zhiling.html>

| 接口名 | 参数 | 返回值 | 官方描述（原文） |
|---|---|---|---|
| `GetCommandPermissionLevel` | 无 | `int`：1-OP可以绕过重生点保护；2-OP可以使用所有单人游戏作弊命令；3-OP可以使用大多数多人游戏中独有的命令；4-OP可以使用所有命令 | 返回设定使用 `/op` 命令时OP的权限等级（对应 server.properties 中的 `op-permission-level` 配置） |
| `GetDefaultPlayerPermissionLevel` | 无 | `int`：0-Visitor；1-Member；2-Operator；3-自定义 | 返回新玩家加入时的权限身份（对应 server.properties 中的 `default-player-permission-level` 配置） |
| `SetCommandPermissionLevel` | `opLevel:int` | `bool` 命令是否执行成功 | 设置当玩家使用 `/op` 命令时OP的权限等级 |
| `SetDefaultPlayerPermissionLevel` | `opLevel:int` | `bool` 命令是否执行成功 | 设置新玩家加入时的权限身份 |

两条 `Set*` 的共同备注（原文）：「此API不会修改已经获取了op的玩家（/ 已经加入过游戏的玩家）的权限等级（身份），仅影响调用API之后才获取op（才新加入）的玩家，建议在游戏初始化时调用此API」。

官方示例（原文）：

```python
comp = serverApi.GetEngineCompFactory().CreateCommand(levelId)
opLevel = comp.GetCommandPermissionLevel()
print "GetCommandPermissionLevel oplevel={}".format(opLevel)
```

### 2.4 魔法指令开关：`AiCommandComponentServer.Enable / Disable`

| 项 | 内容 |
|---|---|
| 所在模块 | `mod.server.component.aiCommandCompServer.AiCommandComponentServer` |
| 组件工厂 | `serverApi.GetEngineCompFactory().CreateAiCommand(playerId)` |
| 端 | 服务端 |
| 出处 | <https://mc.163.com/newdev/docs/api/jiekou/shiti/mofazhiling.html> |

这是**「魔法指令」在 ModAPI 里唯一一组正式接口**，只有开/关两个方法，**没有**「注册魔法指令」的 Python 接口（注册在内容管理平台，见第五节）。

`Disable`
- 描述（原文）：关闭官方魔法指令功能。需要在 `ClientLoadAddonsFinishServerEvent` 事件中调用。仅在联机大厅中生效。
- 参数：无
- 返回：`bool` 关闭结果

`Enable`
- 描述（原文）：启用官方魔法指令功能。需要在 `ClientLoadAddonsFinishServerEvent` 事件中调用。仅在联机大厅中生效。
- 参数：无
- 返回：`bool` 启用结果

官方示例（原文，两条对称）：

```python
import mod.server.extraServerApi as serverApi
comp = serverApi.GetEngineCompFactory().CreateAiCommand(playerId)
comp.Disable()
```

```python
import mod.server.extraServerApi as serverApi
comp = serverApi.GetEngineCompFactory().CreateAiCommand(playerId)
comp.Enable()
```

### 2.5 接口名核对（重要）

任务里点名的 `CustomCommand`、`RegisterCommand`、`AddCommand` 这类名字：

- **`RegisterCommand` / `AddCommand`：未找到**（接口索引表 <https://mc.163.com/newdev/docs/api/jiekou/api-suoyinbiao.html> 全文检索无此条目）。
- **`CustomCommand`：只作为事件前缀存在**，即 `CustomCommandTriggerServerEvent`，不存在同名接口。
- 与「注册指令」对应的真实机制是 **JSON 文件**（2.1）与 **内容管理平台配置**（5.3），不是 Python 函数。

---

## 三、ModSDK 关键类（服务器端）

### 3.1 类清单

| 类 | 全名 | 工厂方法 | 承载能力 | 出处 |
|---|---|---|---|---|
| `CommandCompServer` | `mod.server.component.commandCompServer.CommandCompServer` | `CreateCommand(levelId)` | 执行指令、OP/玩家权限等级 | <https://mc.163.com/newdev/docs/api/jiekou/shijie/zhiling.html> |
| `AiCommandComponentServer` | `mod.server.component.aiCommandCompServer.AiCommandComponentServer` | `CreateAiCommand(playerId)` | 魔法指令开关 | <https://mc.163.com/newdev/docs/api/jiekou/shiti/mofazhiling.html> |
| `MsgComponentServer` | `mod.server.component.msgCompServer.MsgComponentServer` | `CreateMsg(playerId)` / `CreateMsg(levelId)` | 聊天框消息发包 | <https://mc.163.com/newdev/docs/api/jiekou/shijie/xiaoxi.html> |
| `ChatExtensionComponentServer` | `mod.server.component.chatExtensionCompServer.ChatExtensionComponentServer` | `CreateChatExtension(playerId)` | 官方聊天扩展（前缀、常用短语） | <https://mc.163.com/newdev/docs/api/jiekou/shiti/guanfangliaotiankuozhan.html> |

### 3.2 `MsgComponentServer`（聊天发包，机器人回话要用）

出处：<https://mc.163.com/newdev/docs/api/jiekou/shijie/xiaoxi.html>

| 接口名 | 签名 | 返回 | 官方描述（原文） |
|---|---|---|---|
| `NotifyOneMessage` | `NotifyOneMessage(playerId, msg, color)` — `color` 为颜色样式代码字符串，**默认为白色**（原文未给出具体颜色码值，勿臆测） | 无 | 给指定玩家发送聊天框消息 |
| `SendMsg` | `SendMsg(name, msg)` | `bool` 设置结果 | 模拟玩家给所有人发送聊天栏消息 |
| `SendMsgToPlayer` | `SendMsgToPlayer(fromEntityId, toEntityId, msg)` | 无 | 模拟玩家给另一个玩家发送聊天栏消息 |

`SendMsg` 备注（原文）：`name` 参数需要设置玩家的名字（可通过 name 组件的 `GetName` 接口获取），如果设置的玩家名字不存在，则随机找一个玩家发出该消息。

官方示例（原文）：

```python
comp = serverApi.GetEngineCompFactory().CreateMsg(playerId)
comp.NotifyOneMessage(playerId, "test", "§c")
```

### 3.3 `ChatExtensionComponentServer`（官方聊天扩展）

出处：<https://mc.163.com/newdev/docs/api/jiekou/shiti/guanfangliaotiankuozhan.html>

| 接口名 | 参数 | 返回 | 要点（原文摘要） |
|---|---|---|---|
| `AddCommonPhrases` | `id:int`, `content:str` | `bool` | 添加常用短语；单人模式单模组最多 12 条，**联机大厅和网络服无条数限制**；文本限 20 字 |
| `RemoveCommonPhrases` | `id:int` | `bool` | 移除常用短语 |
| `Enable` | 无 | `bool` | 启用；**需要在 `ClientLoadAddonsFinishServerEvent` 中调用**；仅联机大厅和网络服生效 |
| `Disable` | 无 | `bool` | 关闭；同上限制 |
| `RegisterChatPrefix` | `prefix:str`, `prefixColor:str` | `bool` | 注册聊天前缀；仅主界面消息框与聊天界面游戏频道生效；建议在 `AddServerPlayerEvent` 里调用；前缀限 10 字 |
| `SetShowOfficialPhrases` | `show:bool` | `bool` | 是否显示官方常用短语；仅联机大厅和网络服生效 |
| `SetShowSocialNearbyInfo` | `show:bool` | `bool` | 是否显示「同游戏玩家是否在附近」信息 |

官方示例（原文）：

```python
comp = serverApi.GetEngineCompFactory().CreateChatExtension(playerId)
comp.RegisterChatPrefix("魔王", serverApi.GenerateColor('RED'))
```

### 3.4 监听方式（`ListenForEvent`）

自定义指令、聊天事件都是**引擎系统事件**，用 `serverApi.GetEngineNamespace()` / `GetEngineSystemName()` 监听；魔法指令是**独立系统名** `aiCommand`（见 4.10）。官方 `ServerChatEvent` 示例原文：

```python
# 监听引擎的事件 ：self指ServerSystem类的实例 ServerChatEvent是系统事件
self.ListenForEvent(serverApi.GetEngineNamespace(),
                    serverApi.GetEngineSystemName(),
                    "ServerChatEvent",
                    self, self.OnServerChat)
```

---

## 四、事件列表（指令/聊天/输入相关）

出处总表：<https://mc.163.com/newdev/docs/api/shijian/shijie.html>（世界类，指令与聊天事件都在此页）、<https://mc.163.com/newdev/docs/api/shijian/UI.html>、<https://mc.163.com/newdev/docs/api/shijian/fangkuai.html>、索引表 <https://mc.163.com/newdev/docs/api/shijian/shijiansuoyinbiao.html>。

### 4.1 `CustomCommandTriggerServerEvent`（自定义指令核心事件）

| 项 | 内容 |
|---|---|
| 端 | 服务端 |
| 描述（原文） | 自定义命令触发事件 |

参数（原文）：

| 参数名 | 数据类型 | 说明 |
|---|---|---|
| `command` | str | 自定义命令名称，对应 json 中的 `name` 字段 |
| `args` | list(dict) | 自定义命令参数，详情见下方 |
| `variant` | int | 表示是哪条变体，范围 [0, 9]，对应 json 中 `args` 键中的数字，未配置变体则为 0 |
| `origin` | dict | 触发源的信息，详情见下方 |
| `return_failed` | bool | 设置自定义命令是否执行失败，默认为 False，如果执行失败，返回信息以红色字体显示 |
| `return_msg_key` | str | 设置返回给玩家或命令方块的信息，也支持通过语言文件(.lang)定义，默认值为 `commands.custom.success`（自定义命令执行成功） |

返回值：无

`origin` 结构（原文）：

| 键 | 类型 | 解释 |
|---|---|---|
| `entityId` | str | 触发指令的实体id，**若由命令方块触发，则不会含有此字段** |
| `dimension` | int | 指令触发的维度id，0-主世界；1-下界；2-末地；或其他自定义维度 |
| `blockPos` | tuple | 触发指令的实体或命令方块的整数坐标 |

`args[i]` 结构（原文）：

| 键 | 类型 | 解释 |
|---|---|---|
| `name` | str | 参数名称，对应 json 中的 `name` 字段 |
| `type` | str | 参数类型，对应 json 中的 `type` 字段 |
| `value` | any | 参数的值，若玩家没传，则采用 json 中填写的 `default` 的值，但会转为 python 变量格式（如 `null` 转 `None`，`array` 转 `tuple`） |

`type` → `value` 类型映射（原文完整表）：

| type | value 类型 | 解释 |
|---|---|---|
| `int` | int | 整数，如 114 |
| `float` | float | 浮点数，如 5.14 |
| `bool` | bool | 布尔值，如 True |
| `str` | str | 字符串，如 'niganma' |
| `enum` / `enum_short` | str | 开发者在 json 中指定的某个字符串 |
| `block` | str | 方块的 identifier，如 `'minecraft:grass'` |
| `item` | dict | 含有物品名称 |
| `pos` | tuple | 含有三个 float 的坐标，如 (-0.93, 81.25, -5.67) |
| `target` | tuple | 含有对应的所有目标 entityId，如 `('-139816907912', '-263852559602')` |
| `entity` | dict | 含有实体名称 |
| `effect` | dict | 状态效果名称 + `EffectType` 枚举 |
| `dimension` | dict | 维度名称 + 数字 id |
| `biome` | dict | 生物群系名称 + `BiomeType` 枚举 |
| `structure` | dict | 结构名称 + `StructureFeatureType` 枚举 |
| `enchant` | dict | 附魔名称 + `EnchantType` 枚举 |

### 4.2 `GlobalCommandServerEvent`（全量指令钩子）

| 项 | 内容 |
|---|---|
| 端 | 服务端 |
| 描述（原文） | 服务端全局命令事件，包括聊天栏发送、`SetCommand` 接口、命令方块（矿车）、行为包动画执行命令 |

参数（原文）：`entityId`(str，执行命令的实体id，**如果没有此键，则是命令方块执行的命令**)、`command`(str，将要被执行的命令)、`blockPos`(tuple(int,int,int))、`dimension`(int)、`cancel`(bool，设为 True 可取消命令执行)。返回值：无。

官方示例参数（原文）：

```python
{
 'cancel' : False,
 'entityId' : '-8589934591',
 'command' : '/kill @e',
 'dimension' : 0,
 'blockPos' : (227,66,569)
}
```

```python
{
 'cancel' : False,
 'command' : '/say I am a command_block',
 'dimension' : 0,
 'blockPos' : (226,64,579)
}
```

### 4.3 `CommandEvent`（玩家指令请求 Hook）

| 项 | 内容 |
|---|---|
| 端 | 服务端 |
| 描述（原文） | 玩家请求执行指令时触发 |
| 参数 | `entityId`(str 玩家ID)、`command`(str 指令字符串)、`cancel`(bool 是否取消) |
| 返回 | 无 |

备注（原文）：「该事件是玩家请求执行指令时触发的Hook，**该事件不响应命令方块的指令和通过 modSDK 调用的指令**，阻止玩家的该条指令只需要将 cancel 设置为 True」。

> 这条备注很关键：`CommandEvent` 只抓玩家手输，`GlobalCommandServerEvent` 才抓 `SetCommand` / 命令方块路径。

### 4.4 `ServerChatEvent`（聊天接收，可改写/拦截）

| 项 | 内容 |
|---|---|
| 端 | 服务端 |
| 描述（原文） | 玩家发送聊天信息时触发 |

参数（原文）：

| 参数名 | 类型 | 说明 |
|---|---|---|
| `username` | str | 玩家名称 |
| `playerId` | str | 玩家id |
| `message` | str | 玩家发送的聊天消息内容 |
| `cancel` | bool | 是否取消这个聊天事件，若取消可以设置为 True |
| `bChatById` | bool | 是否把聊天消息发送给指定在线玩家，而不是广播给所有在线玩家 |
| `bForbid` | bool | 是否禁言，**仅 apollo 可用**。true：被禁言，玩家聊天会提示「你已被管理员禁言」 |
| `toPlayerIds` | list(str) | 接收聊天消息的玩家id列表，`bChatById` 为 True 时生效 |
| `gameChatPrefix` | str | 设置当前玩家在网易聊天界面中的前缀，**字数限制 4** |
| `gameChatPrefixColorR/G/B` | float | 前缀颜色 rgb，范围 [0,1]，非数字会被置 0；`cancel` 为 True 会取消本次前缀/颜色修改 |

官方示例（原文）：

```python
def OnServerChat(self, args):
    #可以设置username或者message的样式代码 详见mc维基 样式代码
    args["username"] = "§rl"+args[username]+"§r"
    args["message"] = "test"
    args["gameChatPrefix"] = "史蒂夫1号"        # 最终显示前缀：史蒂夫1
    args["gameChatPrefixColorR"] = 1.0
    args["gameChatPrefixColorG"] = 0.0
    args["gameChatPrefixColorB"] = 0.0         # 最终前缀底板颜色rgb：(1.0, 0.0, 0.0) 红色
    logger.info("ServerChatEvent %s" % args)
```

### 4.5 `OnCommandOutputServerEvent` / `OnCommandOutputClientEvent`

| 事件 | 端 | 描述（原文） | 参数 |
|---|---|---|---|
| `OnCommandOutputServerEvent` | 服务端 | Command 命令执行成功事件 | `command`(str 命令名称)、`message`(str 命令返回的消息) |
| `OnCommandOutputClientEvent` | 客户端 | 当 command 命令有成功消息输出时触发 | `command`(str)、`message`(str) |

共同备注（原文）：「部分命令在返回的时候没有命令名称，`SetCommand` 接口需要 `showOutput` 参数为 True 时才会有返回」。

### 4.6 `ClientLoadAddonsFinishServerEvent`（魔法指令开关的前置条件）

| 项 | 内容 |
|---|---|
| 端 | 服务端 |
| 描述（原文） | 触发时机：客户端mod加载完成时，服务端触发此事件。服务器可以使用此事件，往客户端发送数据给其初始化。 |
| 参数 | `playerId`(str 玩家id) |
| 返回 | 无 |

`AiCommandComponentServer.Enable/Disable` 与 `ChatExtensionComponentServer.Enable/Disable` 都要求在该事件里调用，出处见 2.4 / 3.3。

### 4.7 `PlayerChatButtonClickClientEvent`（聊天输入入口）

| 项 | 内容 |
|---|---|
| 端 | 客户端 |
| 描述（原文） | 玩家点击聊天按钮或回车键触发呼出聊天窗口时客户端抛出的事件 |
| 参数 | 无 |
| 返回 | 无 |
| 出处 | <https://mc.163.com/newdev/docs/api/shijian/UI.html> |

### 4.8 `CommandBlockUpdateEvent`（命令方块改指令）

| 项 | 内容 |
|---|---|
| 端 | 服务端 |
| 描述（原文） | 触发时机：玩家尝试修改命令方块的内置命令时 |
| 关键参数 | `playerId`(str)、`playerUid`(int/long)、`command`(str 企图修改的命令内容)、`isBlock`(bool)、`blockX/Y/Z`(int，`isBlock` 为 True 时有效)、`victimId`(str，`isBlock` 为 False 时有效)、`cancel`(bool，True 可阻止修改) |
| 出处 | <https://mc.163.com/newdev/docs/api/shijian/fangkuai.html> |

### 4.9 `CommandBlockContainerOpenEvent`

端点：服务端；描述（原文）：「触发时机：玩家点击命令方块，尝试打开命令方块的设置界面」。其余字段在抓取文本中被同名条目挤压，**未完整取到**（见第七节）。出处：<https://mc.163.com/newdev/docs/api/shijian/fangkuai.html>

### 4.10 `Minecraft / aiCommand` —— 魔法指令的事件通道（**非标准事件表条目**）

这是「魔法指令」真正的开发接入点，**不在事件索引表里**，只写在开发指南中：

出处：<https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/13-%E6%A8%A1%E7%BB%84SDK%E7%BC%96%E7%A8%8B/12-%E9%AD%94%E6%B3%95%E6%8C%87%E4%BB%A4%E5%8A%9F%E8%83%BD.html>

原文：

> 在组件中使用SDK的 `ListenForEvent` 接口监听 `namespace="Minecraft"`，`systemName="aiCommand"`，`eventName` 为上一步配置的事件名，回调函数的参数包含了 `playerId` 参数表示输入提示语的玩家的 `entityId`。

官方示例（原文，Python 2 语法）：

```python
class MySystem(ServerSystem):
    def __init__(self, namespace, systemName):
        # 省略一些初始化
        self.ListenForEvent('Minecraft', 'aiCommand', 'neteasemcgood', self, self.neteasemcgood)

    def neteasemcgood(self, args):
        print args['playerId'], "说：我的世界越来越好"
```

对照配置：提示语「我的世界越来越好」↔ 事件名 `neteasemcgood`；玩家在魔法指令界面输入该提示语时，走的事件名就是 `neteasemcgood`。

### 4.11 事件计数

- 指令/聊天/输入相关的**事件条目：10 个**（4.1–4.10 中 4.1~4.9 为 9 个标准事件 + 4.10 的 `aiCommand` 通道）。
- 另有 **1 个仅在索引表出现、无独立说明段**的同类事件：`PlayerChatButtonClickClientEvent` 已单列（4.7），故上表已含。

---

## 五、「魔法指令」玩法推断（官方名词确认）

### 5.1 结论：它是**官方功能名**，不是 Mod 名，也不是某个组件的名字

官方文档有独立页面「魔法指令功能」，直接定义（原文，<https://mc.163.com/newdev/docs/mcguide/20-%E7%8E%A9%E6%B3%95%E5%BC%80%E5%8F%91/13-%E6%A8%A1%E7%BB%84SDK%E7%BC%96%E7%A8%8B/12-%E9%AD%94%E6%B3%95%E6%8C%87%E4%BB%A4%E5%8A%9F%E8%83%BD.html>）：

> 魔法指令是中国版官方近期推出的功能，可以使用玩家输入的中文提示来生成MC原生的指令。
> 魔法指令可以用于手机平台，非网络游戏的所有模式。
> 需要开启作弊才能使用魔法指令。

关键限制（全部原文摘录）：

| 限制 | 原文 |
|---|---|
| 开发者白名单 | 功能暂时不向所有开发者发布，仅位于功能白名单中的开发者可以使用。 |
| 注册位置 | 注册魔法指令的位置在**开发者内容管理平台的组件管理中**。 |
| 数量 | 每个作品最多可配置 **10 条**魔法指令，每条由提示语和事件名组成 |
| 提示语规则 | 仅中文，字数不超过 20 字，不可与本资源其余提示语重名 |
| 事件名规则 | 仅可输入字母和数字，限制长度在 20 位以内，不可与本资源其余事件名重名 |
| 命名空间建议 | 事件名最好保证在中国版的所有组件注册的魔法指令中保持唯一……增加一些特定的前缀或者后缀（作用类似组件的命名空间），并且不要出现特别短的事件名 |
| 命中行为 | 如果玩家的提示输入，与注册的指令**完全相同**，将**不再生成指令**，而是执行开发者定义的功能。 |
| 测试环境 | 魔法指令功能**无法在开发者启动器的 Mod PC 开发包中使用**。目前只能在**手机测试版**中使用。 |
| 手机测试版特性 | 手机测试版的魔法指令，不会消耗次数；即使提示语不能命中内容管理平台中配置的魔法指令，也不会尝试使用 AI 生成指令。即此版本仅用于测试开发者配置的魔法指令。 |
| 审核 | 在注册提示语时，请保持文明，提示语也是审核的一环 |
| 提示语设计禁忌 | 提示语最好不好出现纯原生的效果，例如「给我一些钻石」，会影响原生的魔法指令功能的使用；提示语最好仅与注册提示语的组件关联；由于玩家会尝试通过语音转文字功能使用魔法指令，请注意不要注册容易出现发音错误的提示语 |

### 5.2 运行时形态（可确认的部分）

- **入口在手机端 UI**，玩家用中文提示（支持语音转文字）；有「次数」概念（测试版不消耗）。
- 未命中已注册提示语时：正式版走**官方 AI 生成原生指令**（文档称「影响原生的魔法指令功能的使用」隐含此路径）；手机测试版不走 AI。
- 命中已注册提示语时：**不生成原生指令**，直接进开发者的事件回调。
- 官方 ModAPI 侧对它的控制面只有 `AiCommandComponentServer.Enable/Disable`，且**仅联机大厅生效**（2.4）。

### 5.3 「玩法上线时间」这类外部信息

搜索引擎另给出百度百科《我的世界:移动版》条目，称「2023 年底 v2.9.5.234858 版本……魔法指令玩法上线……借助 AI 功能，允许玩家通过语音输入实现指令操作」。**该条为第三方来源，非官方文档，本文不作为接口依据**，仅记录于此：<https://baike.baidu.com/item/%E6%88%91%E7%9A%84%E4%B8%96%E7%95%8C%EF%BC%9A%E7%A7%BB%E5%8A%A8%E7%89%88/68077959>

### 5.4 与「自定义指令」的关系

| 维度 | 自定义指令（netease_commands） | 魔法指令（aiCommand） |
|---|---|---|
| 触发方式 | 玩家打 `/name 参数`，或 `SetCommand` | 玩家在魔法指令 UI 输入中文提示语 |
| 注册位置 | 行为包 JSON 文件 | 开发者内容管理平台（组件管理） |
| 数量上限 | 参数变体 10 套；指令条数按文件数 | 每个作品 **10 条** |
| 开发侧入口 | `CustomCommandTriggerServerEvent` | `ListenForEvent('Minecraft','aiCommand',事件名,...)` |
| 参数 | 结构化 `args`（含 `type`/`default`/`variant`） | **只有 `playerId`**，无参数解析 |
| 开关 | 无（装了包就有） | `AiCommandComponentServer.Enable/Disable`（仅联机大厅） |
| 可用环境 | Mod PC / 手机 / 服务器 | **仅手机平台、非网络游戏模式**；Mod PC 不可用 |

一句话：**魔法指令不是「自定义指令的别名」，而是「中文提示 → 指令」的另一条入口，且它命中开发者配置后完全绕过指令解析，直接进事件。**

---

## 六、对 nc 机器人的可用点

先明确 nc 是什么（来自本仓库 `README.md`：基岩版客户端，Go + gophertunnel，只做「进服」，`internal/netease` 实现 PyRpc 进服握手）。所以 nc 是**协议层客户端**，不是模组宿主，它的能力边界是「发什么包」，而本文档里的接口全部是**服务端 Python 模组侧**的。据此分三层说：

### 6.1 直接可用（不需要碰 SDK）

1. **发指令文本 → 服务端 `GlobalCommandServerEvent` 可见**
   文档明确 `GlobalCommandServerEvent` 覆盖「**聊天栏发送**、`SetCommand` 接口、命令方块（矿车）、行为包动画执行命令」（4.2）。也就是说 nc 只要像正常客户端那样把指令/聊天发出去，装了模组的服务器就能收到并可 `cancel`。这是 nc 侧唯一「一定能对上号」的链路。
2. **发聊天文本 → 服务端 `ServerChatEvent` 可见**
   `ServerChatEvent` 是「玩家发送聊天信息时触发」（4.4），并可改写 `message` / 加前缀 / `cancel`。nc 发出的聊天在模组服上同样会被这条事件接住。
3. **注意 `CommandEvent` 抓不到 mod 发起的指令**
   4.3 的备注写明它「不响应命令方块的指令和通过 modSDK 调用的指令」——反过来说，**玩家（含 nc 这种客户端）手打的指令会走 `CommandEvent`**，这是判断「nc 发的指令到底有没有被当成玩家输入」的最干净探针。

### 6.2 需要目标服务器配合才有（nc 单方面做不到）

1. **触发自定义指令**：只有当服务器行为包里存在对应 `netease_commands/*.json` 且 `permission_level` 允许当前身份时，nc 发的 `/指令名 参数` 才会进 `CustomCommandTriggerServerEvent`（2.1 / 4.1）。`permission_level` 的 `any` 才是「任何人都能跑」，其余三档都要求操作员/主机/专用服务器。
2. **权限门槛**：能否执行作弊类指令取决于 `op-permission-level` 与 `default-player-permission-level`，服务端可用 `GetCommandPermissionLevel` / `GetDefaultPlayerPermissionLevel` 读出（2.3）。`SetCommand` 的备注还多一条硬限制：「极限模式下 需要开启作弊的指令无法调用」（2.2）——这条同样约束服务器侧代发。
3. **回包/回显**：若希望 nc 能看到指令返回，服务端必须用 `SetCommand(..., showOutput=True)`，才会触发 `OnCommandOutputServerEvent/ClientEvent`（4.5）；普通聊天回包则可走 `NotifyOneMessage` / `SendMsg`（3.2）。

### 6.3 借用不了（明确否定，别在这上面花时间）

1. **魔法指令通道 nc 无法直接使用。** 理由三条，全部有原文支撑：
   - 入口是**手机端 UI + 语音/中文提示**，不是协议包（5.2、5.1「魔法指令可以用于手机平台」）；
   - 开发侧注册在**内容管理平台**，且**需要功能白名单**（5.1）——不是代码里能开的东西；
   - `ListenForEvent('Minecraft','aiCommand', ...)` 的 `eventName` 必须先在平台上配好，否则事件永不触发；而 nc 侧没有任何 API 能构造这个「提示语 → 事件名」的映射。
   - 唯一相关接口 `AiCommandComponentServer.Enable/Disable` 是**服务端模组**调用、**仅联机大厅生效**（2.4），nc 无法调用它，也无法通过它伪造一次魔法指令。
2. **不存在「客户端 SDK 指令接口」可借。** 索引表全文无 `RegisterCommand`/`AddCommand`（2.5），也没有客户端侧的指令注册接口；`SetCommand` 只有服务端模块（2.2）。
3. **`GetEngineCompFactory()` 这类入口只在 Python 模组进程里存在**，nc 是独立进程的外部客户端，两者不共享运行时。

### 6.4 给 nc 的落地建议（按可行性排序）

1. 先用 `GlobalCommandServerEvent`（服务器装了任何监听模组时）做**「我的包到底有没有被解析成指令」**的判据；纯原版服务器没有这个事件，就退化为看 `OnCommandOutput*` 或聊天回显。
2. 若目标是「让 nc 发一条能用的话」：优先发**原生指令**（走 `SetCommand` 同款语法），而不是指望自定义指令或魔法指令——后两者都需要服务器资源配合。
3. 若目标服务器是自己可控的：在模组侧用 `CommandEvent` + `GlobalCommandServerEvent` 双钩子，就能把「玩家手输」和「程序代发」分开统计，这对验证 nc 的行为最有用。
4. 魔法指令这条线，只有在「手机端 + 平台白名单 + 已配 10 条提示语」三件事同时成立时才有意义，**与 nc 的协议层无关**。

---

## 七、没找到的部分（明确列出，别编）

| # | 没找到的东西 | 已核查的位置 | 结论 |
|---|---|---|---|
| 1 | `RegisterCommand` / `AddCommand` 接口 | 接口索引表 <https://mc.163.com/newdev/docs/api/jiekou/api-suoyinbiao.html> 全文 | **不存在**。中国版注册指令靠 JSON 文件与内容管理平台，不是 Python 函数 |
| 2 | `CustomCommand` 接口 | 同上 | 无此接口；只有事件 `CustomCommandTriggerServerEvent` |
| 3 | 「魔法指令」的 Python 注册接口（形如 `RegisterAICommand` / `AddMagicCommand`） | <https://mc.163.com/newdev/docs/api/jiekou/shiti/mofazhiling.html>（该分类下**只有 Enable/Disable 两条**） | **不存在**。注册只能在开发者内容管理平台的「组件管理」里做，且需白名单 |
| 4 | `aiCommand` 系统的独立事件文档页 | 事件索引表、事件·世界/实体/玩家/方块/物品/控制/UI/联机大厅各页 | **未找到**。`Minecraft/aiCommand` 只在「魔法指令功能」指南里出现，事件表里查不到 |
| 5 | 魔法指令回调的完整参数表（除 `playerId` 外还有什么） | 同上指南页 | **未找到**，原文只写了「回调函数的参数包含了 playerId 参数」 |
| 6 | 客户端侧的 `CustomCommandTrigger*ClientEvent` | 事件索引表全文 | **未找到**。自定义指令只有服务端触发事件 |
| 7 | `CommandBlockContainerOpenEvent` 的完整参数表 | <https://mc.163.com/newdev/docs/api/shijian/fangkuai.html> 正文抽取 | 只取到「触发时机：玩家点击命令方块，尝试打开命令方块的设置界面」，字段被相邻条目挤压，**参数未取全** |
| 8 | 「魔法指令」提示语的平台配置界面截图/字段定义 | <https://mcdev.webapp.163.com/#/login> | **登录墙**，只能确认入口存在，页面内容不可见 |
| 9 | `apidocs.html` 的目录树 | <https://mc.163.com/m/dev/apidocs.html> | HTTP 200 但**正文空壳**（JS 渲染），只吐出「模组API文档 / 概述」两个词 |
| 10 | 旧版 `mcdocs/1-ModAPI/...` 路径的接口页 | `https://mc.163.com/dev/mcmanual/mc-dev/mcdocs/1-ModAPI/接口/命令/SetCommand.html` 等 | HTTP 200 但**全部返回同一个 6802 字节壳页**，旧 ModAPI 路径已废弃，须走 `newdev` 站 |
| 11 | 官方对「魔法指令」上线版本/日期的说明 | 更新信息 3.10 / 3.9 页、`newdev` 搜索 | 版本更新页里无「魔法指令」上线条目；上线时间只见于第三方百科（5.3），**不算官方出处** |
| 12 | nc 与这些接口之间的任何官方桥接（协议包级说明） | 本文档站全部页面 | **不存在**。官方文档只覆盖 ModAPI / Apollo / PresetAPI / ShaderSDK，无 Bedrock 协议层文档 |

---

## 附：本次抓到的接口/事件速查（供交叉核对）

**Python 接口 17 个**

| 类 | 接口 | 数量 |
|---|---|---|
| `CommandCompServer` | `SetCommand`、`GetCommandPermissionLevel`、`SetCommandPermissionLevel`、`GetDefaultPlayerPermissionLevel`、`SetDefaultPlayerPermissionLevel` | 5 |
| `AiCommandComponentServer` | `Enable`、`Disable` | 2 |
| `MsgComponentServer` | `NotifyOneMessage`、`SendMsg`、`SendMsgToPlayer` | 3 |
| `ChatExtensionComponentServer` | `AddCommonPhrases`、`RemoveCommonPhrases`、`Enable`、`Disable`、`RegisterChatPrefix`、`SetShowOfficialPhrases`、`SetShowSocialNearbyInfo` | 7 |

**事件 10 个**：`CustomCommandTriggerServerEvent`、`GlobalCommandServerEvent`、`CommandEvent`、`ServerChatEvent`、`OnCommandOutputServerEvent`、`OnCommandOutputClientEvent`、`ClientLoadAddonsFinishServerEvent`、`PlayerChatButtonClickClientEvent`、`CommandBlockUpdateEvent`、`CommandBlockContainerOpenEvent`
**另有 1 条非标准事件通道**：`namespace=Minecraft` / `systemName=aiCommand` / `eventName=平台配置值`（魔法指令）

**JSON 配置 1 套**：`behavior/netease_commands/*.json`（`format_version`/`name`/`description`/`permission_level`/`args`/`args1..args9`）
