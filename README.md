# rpgo

一个游戏制作工具：**参考 RPG Maker MV 式的编辑器 + 自研 2D 游戏运行时**。
在编辑器里用积木（Blockly）拼出事件指令，发布成独立游戏包，由自己的引擎解释运行。

> 项目处于早期开发阶段：编辑器壳与积木事件编辑已可用，地图编辑、数据库、
> 战斗与发布流程在路线图上。完整设计见 [文档](docs/)。

## 特性速览

- **积木化事件编辑**：Blockly v13 自定义积木（中文文案、自定义渲染器），
  workspace JSON 版本化存入 SQLite，运行时只认引擎解码出的 IR。
- **RMMV 式编辑器布局**：菜单栏 / 工具栏 / 三栏可拖拽 Splitter /
  事件标签页 / 图块板 / 地图列表 / 状态栏。
- **自己的运行时**：基于 [MyGo](https://github.com/egoist/mygo) 原生 UI
  （固定步长 Game/Update/Draw、像素缩放、相机跟随），跨桌面与移动端。
- **数据本地化**：GORM + SQLite（纯 Go 驱动），工程数据存于用户目录
  `rpgo.db`；发布时导出只读快照 DB + 素材 → 游戏包。

## 技术栈

| 层              | 选型                                                     |
| --------------- | -------------------------------------------------------- |
| 桌面壳 / 运行时 | MyGo 1.0 beta（Go，无 CGO）                              |
| 编辑器前端      | Vue 3 + Element Plus + Tailwind + Blockly 13             |
| 存储            | GORM + SQLite（glebarez 纯 Go 驱动）                     |
| 引擎            | `engine/` 纯 Go（积木 JSON → IR → 解释执行），不依赖框架 |

## 目录结构

```
main.go            编辑器入口（MyGo 窗口 + 前端绑定）
cmd/player         玩家运行时 demo
cmd/dump-events    开发工具：从 SQLite 打印事件 IR
engine/blockjson   积木 JSON → 引擎 IR 解码
project/           GORM 数据服务（工程/事件/地图）
src/               编辑器前端（Vue 组件、积木定义、工具箱）
docs/              VitePress 文档站
```

## 快速开始

需要 [Go](https://go.dev/dl/) 1.27+ 与 [bun](https://bun.sh/)；
Linux 另需 WebKitGTK（macOS / Windows 系统自带 webview）。

```sh
bun install         # 安装前端依赖
bun run dev         # 启动编辑器（热更新）
go run ./cmd/player # 另开终端：运行时 demo（方向键走动）
```

在编辑器里点顶部「＋」新建事件，从右列调色板点击或拖拽积木进画布，
改动自动保存到 `~/.config/rpgo/rpgo.db`。搭几条积木后可运行
`go run ./cmd/dump-events` 查看「编辑器 → 存储 → 引擎」的完整数据链路。

## 常用命令

| 命令                                                   | 作用                          |
| ------------------------------------------------------ | ----------------------------- |
| `bun run dev`                                          | 编辑器开发模式                |
| `bun run build`                                        | 打包可分发的编辑器/应用       |
| `bun run typecheck` / `go vet ./...` / `go test ./...` | 检查与测试                    |
| `bun run generate`                                     | 重新生成 Go → TypeScript 绑定 |
| `bun run docs:dev`                                     | 本地预览文档站                |

## 参与开发

先读 [AGENTS.md](AGENTS.md)（硬性约定与已踩过的坑）和
`docs/guide/`（起步 / 架构 / 新增积木流程）。

## 许可

本项目基于 [MIT 许可证](./LICENSE) 开源。

## 感谢

感谢这些优秀的开源项目：

- [MyGo](https://github.com/egoist/mygo)
- [Vue](https://vuejs.org/)
- [Blockly](https://developers.google.com/blockly)
- [Element Plus](https://element-plus.org/)
- [GORM](https://gorm.io/)。
