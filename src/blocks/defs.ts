import * as Blockly from "blockly";

/**
 * 积木集（模板 MVP）。
 *
 * 这里的积木类型、字段名、输入名与 Go 侧 `engine/blockjson/decode.go`
 * 是同一份序列化契约：改任何一边都要同步另一边，并升 serialize.FORMAT_VERSION。
 * 后续加积木的流程：defs 定义 → toolbox 归类 → decode.go 加 op → decode_test 加用例。
 *
 * 注意：数值输入的影子块**不写在这里**——v13.5.1 的建块路径（block.ts
 * `inputFromJson`）已不处理 args0 的 `shadow` 属性，写了也不会实例化。
 * 影子定义统一放在 toolbox.ts 的条目 state 里。
 */
const blockDefs = [
  {
    type: "rpgo_move",
    message0: "移动 %1 步",
    args0: [{ type: "input_value", name: "STEPS", check: "Number" }],
    previousStatement: null,
    nextStatement: null,
    colour: "#3aa76d",
    tooltip: "让角色移动若干步",
  },
  {
    type: "rpgo_dialog",
    message0: "说话 %1",
    args0: [{ type: "field_input", name: "TEXT", text: "你好" }],
    previousStatement: null,
    nextStatement: null,
    colour: "#4a86c8",
    tooltip: "显示一行对话",
  },
  {
    type: "rpgo_wait",
    message0: "等待 %1 秒",
    args0: [{ type: "input_value", name: "SECONDS", check: "Number" }],
    previousStatement: null,
    nextStatement: null,
    colour: "#c99b2e",
  },
  {
    type: "rpgo_repeat",
    // C 形的语句输入必须单独一行（message1），与文本同行会被 Blockly 折行，
    // 导致父块宽度不包住子块、连接看起来有缝。
    message0: "重复 %1 次",
    args0: [
      { type: "input_value", name: "TIMES", check: "Number" },
    ],
    message1: "%1",
    args1: [{ type: "input_statement", name: "SUBSTACK" }],
    previousStatement: null,
    nextStatement: null,
    colour: "#c99b2e",
  },
  {
    type: "rpgo_if_key",
    message0: "如果按下 %1",
    args0: [
      {
        type: "field_dropdown",
        name: "KEY",
        options: [
          ["左", "left"],
          ["上", "up"],
          ["右", "right"],
          ["下", "down"],
          ["空格", "space"],
          ["回车", "enter"],
        ],
      },
    ],
    message1: "则 %1",
    args1: [{ type: "input_statement", name: "SUBSTACK" }],
    previousStatement: null,
    nextStatement: null,
    colour: "#c99b2e",
  },
] as unknown as Parameters<typeof Blockly.defineBlocksWithJsonArray>[0];

let registered = false;

export function registerBlocks(): void {
  if (registered) return;
  registered = true;
  Blockly.defineBlocksWithJsonArray(blockDefs);
}
