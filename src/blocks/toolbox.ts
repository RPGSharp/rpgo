import type { BlocklyOptions } from "blockly";

/**
 * 左侧工具箱，按 RMMV 事件页的心智分组。
 * 注意：Blockly v13 起条目必须是对象（kind:"block"），字符串简写已移除。
 *
 * **影子块必须写在条目 state 里**（`inputs:{名:{shadow:{…}}}`）：13.5.1 源码
 * （block.ts `inputFromJson`）确认积木定义 args0 的 `shadow` 属性在建块路径上
 * 完全不生效，只写定义不会实例化影子。写在条目里 flyout 会实例化影子积木，
 * 调色板点击序列化（getShadowState(true)）也才能带出 STEPS 等数值输入。
 */
const num = (v: number) => ({ type: "math_number", fields: { NUM: String(v) } });
export const toolbox = {
  kind: "categoryToolbox",
  contents: [
    {
      kind: "category",
      name: "动作",
      colour: "#3aa76d",
      contents: [
        { kind: "block", type: "rpgo_move", inputs: { STEPS: { shadow: num(1) } } },
        { kind: "block", type: "rpgo_dialog" },
      ],
    },
    {
      kind: "category",
      name: "控制",
      colour: "#c99b2e",
      contents: [
        { kind: "block", type: "rpgo_wait", inputs: { SECONDS: { shadow: num(1) } } },
        { kind: "block", type: "rpgo_repeat", inputs: { TIMES: { shadow: num(10) } } },
        { kind: "block", type: "rpgo_if_key" },
      ],
    },
  ],
} satisfies BlocklyOptions["toolbox"];
