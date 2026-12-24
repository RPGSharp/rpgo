/** 编辑器模式，对应 RMMV 主窗口的「模式1/模式2/模式3」与数据库窗口。 */
export type EditorMode = "map" | "event" | "database";

/** 工具栏里的模式按钮。模式2（事件编辑快捷访问）依赖地图编辑，先禁用。 */
export const EDITOR_MODES: readonly {
  value: EditorMode | "quick";
  label: string;
  disabled?: boolean;
}[] = [
  { value: "map", label: "模式1·地图编辑" },
  { value: "quick", label: "模式2·事件快捷访问", disabled: true },
  { value: "event", label: "模式3·事件编辑" },
];

/** 数据库的 15 类数据（对齐 RMMV 数据库侧栏；地图不在数据库内，走地图列表）。 */
export const DATABASE_CATEGORIES: readonly { key: string; label: string }[] = [
  { key: "system", label: "系统" },
  { key: "actor", label: "角色" },
  { key: "class", label: "职业" },
  { key: "skill", label: "技能" },
  { key: "item", label: "物品" },
  { key: "weapon", label: "武器" },
  { key: "armor", label: "防具" },
  { key: "enemy", label: "敌人" },
  { key: "troop", label: "敌群" },
  { key: "state", label: "状态" },
  { key: "animation", label: "动画" },
  { key: "tileset", label: "图块组" },
  { key: "commonEvent", label: "公共事件" },
  { key: "type", label: "属性" },
  { key: "terms", label: "用语" },
];
