import * as Blockly from "blockly";

/** 序列化契约，与 Go 侧 engine/blockjson 的 meta 校验对应。 */
export const FORMAT_NAME = "rpgo-events";
export const FORMAT_VERSION = 1;

export function saveWorkspace(ws: Blockly.WorkspaceSvg): string {
  const state = Blockly.serialization.workspaces.save(ws);
  return JSON.stringify({ meta: { name: FORMAT_NAME, version: FORMAT_VERSION }, ...state });
}

/** json 为空串时只清空工作区。 */
export function loadWorkspace(json: string, ws: Blockly.WorkspaceSvg): void {
  ws.clear();
  if (!json.trim()) return;
  Blockly.serialization.workspaces.load(JSON.parse(json), ws);
}
