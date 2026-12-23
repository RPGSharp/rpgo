import type { BlocklyOptions } from "blockly";

/**
 * 左侧工具箱，按 RMMV 事件页的心智分组。
 * 注意：Blockly v13 起条目必须是对象（kind:"block"），字符串简写已移除。
 */
export const toolbox = {
  kind: "categoryToolbox",
  contents: [
    {
      kind: "category",
      name: "动作",
      colour: "#3aa76d",
      contents: [
        { kind: "block", type: "rpgo_move" },
        { kind: "block", type: "rpgo_dialog" },
      ],
    },
    {
      kind: "category",
      name: "控制",
      colour: "#c99b2e",
      contents: [
        { kind: "block", type: "rpgo_wait" },
        { kind: "block", type: "rpgo_repeat" },
        { kind: "block", type: "rpgo_if_key" },
      ],
    },
  ],
} satisfies BlocklyOptions["toolbox"];
