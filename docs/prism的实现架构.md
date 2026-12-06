
# prism 工具箱的实现架构（反编译）

APK：`prism工具箱_1.0.5-beta.11.apk`（39.79 MB，sha256 `10AC0C16...`）

## 一、三层结构

```
+-----------------------------------------+
|  WebView 前端（HTML/JS）                 |
|  assets 里的 frontend/js/features/*.js  |
|  （migrate.js / drawing.js / preview.js...）|
+--------------+--------------------------+
               | HTTP 127.0.0.1:<port>
+----------------------------------------+
|  Go 后端（libprism.so，37.8 MB）         |
|  . 253 个 /api/ 端点                     |
|  . Bedrock 协议：flowers-for-machines   |
|  . 网易 HTTP：world-enter / auth-v2 ...   |
|  . NBT：nbt_assigner / nbt_parser       |
|  . 大厅协议：tanlobby                    |
+--------------+--------------------------+
               | RakNet + Bedrock 898 / HTTPS
+----------------------------------------+
|  网易租赁服                              |
+-----------------------------------------+
```

## 二、各层证据

### Android 壳（classes.dex，3.7 MB）

```
包名            com.prismtool.box
入口            com.prismtool.box.BootReceiver
UI              WebView + addJavascriptInterface
前端资源        file:///android_asset/
网络            okhttp3（调 127.0.0.1 的本地服务）
语言            Kotlin（kotlin/jvm/functions 501 处引用）
依赖            androidx.core.view / androidx.webkit
```

**它就是一层壳**：启动 Go 服务 -> WebView 打开前端 -> 前端用 HTTP 调 API。
所有业务逻辑都不在 Java/Kotlin 里。

### Go 核心（libprism.so，37.8 MB）

编译自 `flowers-for-machines`（开源，`github.com/OmineDev/flowers-for-machines`），
源码路径泄露了 670 个 `.go` 文件名：

```
core/minecraft            314 个文件   协议层（packet/protocol/nbt）
tanlobby/core             149 个文件   大厅协议（SCTP over UDP）
core/py_rpc                39 个文件   网易 PyRpc 握手
game_control/game_interface 28 个文件  游戏操作（点击/物品/铁砧/结构备份）
tanlobby/protocol          24 个文件
nbt_parser/block           13 个文件   方块 NBT 解析
nbt_assigner/nbt_block     12 个文件   方块 NBT 写入
core/bunker                12 个文件   登录（Bunker/FunAuth）
nbt_assigner/nbt_console   10 个文件   「操作台」：身边造辅助方块做交互
nbt_assigner/nbt_cache     10 个文件
nbt_parser/item             8 个文件   物品 NBT 解析
game_control/resources_control 8 个文件
mapping/*                   4 个文件   方块映射
```

### 前端（WebView 里的 JS）

```
frontend/js/features/migrate.js    存档迁移
frontend/js/features/drawing.js    绘制
frontend/js/features/preview.js    预览
frontend/js/features/helpers.js
frontend/blocks/*.png              方块图标（大量）
```

## 三、253 个 API 端点（按功能分组）

```
bot      /api/bot/connect . console . status . disconnect
迁移     /api/migrate_export . migrate_import . migrate/start . connect_import
         migrate/session/status . session/stop . dirs . dir/delete
建筑     /api/building/analyze . voxel
预览     /api/preview/generate . zip-building . generate-gif . save-image . scan
相机     /api/camera/start . stop . shot . shots . generate . test
飞行     /api/fly/start . stop . press . teleport . position . sprint . sneak . jump
寻路     /api/pathfinder/goto . follow . stop . log
绘制     /api/draw/create . stroke . apply . state . palette . undo . redo
任务     /api/task/start . stop . list . resume . delete
插件     /api/plugin/run . list . import . export . create . config . reload
AI       /api/ai/chat . answer . models . sessions . skills . snapshot
音乐     /api/music/play . stop . queue . actionbar . note
地图画   /api/mapart/preview
皮肤     /api/skin/build . online-build . online-list . voxelglow
文件     /api/files/read . write . scan . upload . permission/storage
其他     /api/accounts . auth . announcements . version/check . system/restart
```

## 四、和 nc 的对比

| | prism 工具箱 | nc |
|---|---|---|
| 形态 | Android App + WebView + Go 核心 | 纯 Go 命令行 |
| 代码量 | Go 部分 ~37 MB 二进制 | 50,387 行源码 / 27 MB 二进制 |
| 协议库 | flowers-for-machines | 自己 vendored 的 gophertunnel（898） |
| NBT | 完整编解码 + 分类型处理 | 完整编解码（nbtx/pbnbt） |
| 交互 | nbt_console（身边造辅助方块） | 直接 tp 到目标点 |
| 导入 | 有（migrate/import + 建筑 voxel） | load1 / load，两套算法 |
| 导出 | mcworld（level.dat + tiles.bin） | export（mcworld，两种布局） |
| 验证 | 预览（isometric / gif） | blockdiff / nbtdiff / itemdiff |

## 五、核心结论

```
prism 没有我们不会的魔法。

它比 nc 多的：
  . WebView 前端（图形界面、预览、绘制、相机）
  . 大厅协议 tanlobby（进"我的世界大厅"用）
  . nbt_console（在身边造辅助方块做交互 - 我们试过，本服断连）
  . 插件系统、AI 助手、音乐播放

它和 nc 一样做不到的（同一条租赁服）：
  . 告示牌文字（BlockActorData 被清洗）
  . 物品改名（铁砧要 StartItemUseOn，本服断连）
  . replaceitem 带 NBT（本服一律 fail）

原因不在实现，在服务端：这条服拒绝交互类上行包。
```