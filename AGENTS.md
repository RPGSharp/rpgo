# rpgo — 智能体工作约定

rpgo = RPG Maker MV 式游戏编辑器 + 自己的 2D 运行时（MyGo + Vue + Blockly + GORM/SQLite）。
完整文档见 `docs/`（`bun run docs:dev` 预览）。

## 硬性约定

- **一切中文**：代码注释、文档、示例、UI 文案都写中文（目标用户是中国青少年）。
  Go 导出符号的 doc comment 也是中文——它会进 `mygo generate` 生成的 TS 绑定当 JSDoc。
- **`engine/` 不得 import mygo**：引擎是纯 Go（IR、解释器、地图、战斗、存档），
  框架适配只放在 `main.go` / `cmd/` / `project/` 层。
- **Blockly 只是视图**：workspace JSON 版本化存 SQLite `events.blocks_json`；
  运行时只认 `engine/blockjson` 解码出的 IR，不使用 Blockly code generator。
- **玩家运行时不读编辑库**：发布时导出只读快照 DB + 素材 → 游戏包。

## 常用命令

| 命令 | 作用 |
| --- | --- |
| `bun run dev` | 编辑器开发模式 |
| `bun run typecheck` / `go vet ./...` / `go test ./...` | 改完必跑 |
| `bun run generate` | Go 服务签名变了就重新生成 `src/mygo.ts` |
| `go run ./cmd/player` | 运行时 demo |
| `go run ./cmd/dump-events` | 打印事件 IR（数据链路自查） |
| `bun run docs:build` | 文档站构建（自带死链检查） |

## 智能体 Skills

- 真相源只有 `.agents/skills/`；`.claude/` 等智能体专属目录**不提交**（已 gitignore），
  需要时本地建符号链接指回。
- Vue 相关 skill（vuejs-ai/skills，MIT vendored）：动手写 Vue 前先加载
  `vue-best-practices`；排障用 `vue-debug-guides`；组件测试用 `vue-testing-best-practices`。
- **冲突时以本项目修改后的版本为主**：同主题就在原 skill 上改，不另起同名；
  上游升级用 diff 人工合并，禁止整目录覆盖。
- `mygo-skills` 内容由 MyGo CLI 维护，勿手工编辑。
- 规则详情：`.agents/skills/README.md`。

## 已踩过的坑（改动相关区域前必读）

- Blockly v13：toolbox 条目必须 `{kind:"block",type:...}`；`message0` 必须引用全部
  参数（C 形积木写 `%2`）；shadow 只在 flyout/serialization 路径实例化；
  子积木序列化是内联嵌套对象，`math_number` 常为字符串。
- SQLite 保留字 `order`：GORM 用 `gorm:"column:sort_order"`。
- Tailwind 不开 preflight（会破坏 Blockly 字段输入与 Element Plus 样式）。
- e2e 需 `mygo build -debug` + `GOFLAGS="-tags=e2e"`（生产构建剔除 automation）。
