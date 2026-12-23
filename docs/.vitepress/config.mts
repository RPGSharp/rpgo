import { defineConfig } from "vitepress";

export default defineConfig({
  lang: "zh-CN",
  title: "rpgo",
  description: "用积木写剧情的 2D 游戏编辑器",
  // 避开编辑器前端占用的 5173。
  serverPort: 5199,
  lastUpdated: true,
  themeConfig: {
    nav: [
      { text: "指南", link: "/guide/起步" },
      { text: "架构", link: "/guide/架构" },
      { text: "参考", link: "/reference/积木一览" },
    ],
    sidebar: {
      "/guide/": [
        {
          text: "指南",
          items: [
            { text: "跑起来", link: "/guide/起步" },
            { text: "架构总览", link: "/guide/架构" },
            { text: "新增一条积木", link: "/guide/新增积木" },
            { text: "智能体协作与 Skills", link: "/guide/智能体协作" },
          ],
        },
      ],
      "/reference/": [
        {
          text: "参考",
          items: [{ text: "积木一览", link: "/reference/积木一览" }],
        },
      ],
    },
    outline: { label: "本页目录" },
    docFooter: { prev: "上一篇", next: "下一篇" },
    search: { provider: "local" },
  },
});
