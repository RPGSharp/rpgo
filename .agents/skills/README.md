# 智能体 Skills 约定

本项目会被多个编程智能体使用（Qoder、Claude Code、workbuddycode 等），
它们的技能目录各不相同。约定如下，避免多份拷贝互相漂移：

## 唯一真相源：`.agents/skills/`

仓库里**只保留** `.agents/skills/<名字>/SKILL.md` 这一份，
`.claude/`、`.workbuddy/` 等特定智能体的目录**不进仓库**（已在根 `.gitignore` 排除）。

某个智能体需要自家目录时（例如 Claude Code 只读 `.claude/skills`），
在**本地**建符号链接即可，不要提交：

```sh
mkdir -p .claude/skills
ln -sfn ../../.agents/skills/<名字> .claude/skills/<名字>
```

## 上游 vendored 的 Vue skills

以下四个来自 <https://github.com/vuejs-ai/skills>（MIT 协议，版权 hyf0、SerKo），
按上游 commit `198f0cd` 引入：

| skill | 版本 | 用途 |
| --- | --- | --- |
| `vue-best-practices` | 19.1.0 | Vue 3 + `<script setup>` + TS 的写法与性能 |
| `vue-debug-guides` | 19.0.1 | 运行时错误 / 警告 / 异步坑的排查手册 |
| `vue-testing-best-practices` | 1.0.0 | Vitest / Vue Test Utils 组件测试 |
| `create-adaptable-composable` | 17.0.0 | 可复用 composable 的 MaybeRef 入参模式 |

上游还有 `vue-router-*`、`vue-pinia-*`、`vue-options-api-*`、`vue-jsx-*`，
本项目当前技术栈用不到（无 router/pinia，只用 Composition API 和 SFC 模板），
**没有引入**；将来用到时从上游仓库整目录拷进 `.agents/skills/` 并在此登记。

## 冲突与升级规则（重要）

- **以本项目的自定义版本为主。**引入后如与本项目的约定冲突
  （例如中文注释要求、MyGo 平台特殊性），直接在 vendored 的 SKILL.md /
  references 上修改，改动记录进 git 即可。
- 后续需要给智能体写新 skill 时，先查上表有没有同主题的：
  **有则在原 skill 上改，不另起同名新 skill**，避免触发竞争。
- 升级上游：`git clone --depth 1` 后 diff 对应目录，人工合并（不要整目录覆盖，
  会丢掉本地定制），合并后更新上表的 commit 与版本。

## mygo-skills 例外

`mygo-skills` 由 MyGo CLI 自己维护（`mygo` 升级时重新生成，内容是一个
按版本加载指引的薄壳），**不要**手工编辑其内容。
MyGo 脚手架若再生成 `.claude/skills/mygo-skills` 等特定智能体拷贝，
删除或保留在本地均可，但不要提交进仓库。
