<script setup lang="ts">
import type * as Blockly from "blockly";
import { computed, onMounted, shallowRef } from "vue";
import { ElMessage } from "element-plus";
import BlockPalettePanel from "./components/BlockPalettePanel.vue";
import BlockWorkspace from "./components/BlockWorkspace.vue";
import DatabasePanel from "./components/DatabasePanel.vue";
import EditorToolbar from "./components/EditorToolbar.vue";
import EventEditDialog from "./components/EventEditDialog.vue";
import EventTabs from "./components/EventTabs.vue";
import MapListPanel from "./components/MapListPanel.vue";
import MenuBar from "./components/MenuBar.vue";
import StatusBar from "./components/StatusBar.vue";
import TileboardPanel from "./components/TileboardPanel.vue";
import ToolboxPanel from "./components/ToolboxPanel.vue";
import { useEvents } from "./composables/useEvents";
import { DATABASE_CATEGORIES, type EditorMode } from "./mode";
import type { EventInfo } from "./mygo";

/**
 * 编辑器外壳，布局对齐 RMMV 主窗口（实机截图）：
 * 菜单栏（文件/编辑/模式/绘图/缩放/工具/游戏/帮助）/ 工具栏 /
 * 主体用 el-splitter（lazy）分三区（左列 | 中央编辑区 | 右列），左右设 min 防压缩；
 * 左列内部再纵向 split 为图块板 + 地图列表 / 底部状态栏（分格）。
 * 配色沿用 Element Plus 默认主题。
 * 模式3：中央区顶部 = 事件标签页（单击切页、双击弹编辑模态框、＋/× 增删），
 * 左上 = 积木分类面板、右列 = 该分类的积木调色板（点击积木加入画布）。
 */
const mode = shallowRef<EditorMode>("event");
const activeCategory = shallowRef("system");
/** 事件模式所选积木分类（左上 ToolboxPanel ↔ 右列 BlockPalettePanel 共享）。 */
const toolboxCategory = shallowRef("动作");
const {
  events,
  selectedId,
  selected,
  load,
  select,
  add,
  remove,
  rename,
} = useEvents();

/** BlockWorkspace 注入完成后回传；卸载时置 null。 */
const blockWorkspace = shallowRef<Blockly.WorkspaceSvg | null>(null);
/** 非 null 即打开事件编辑模态框。 */
const editing = shallowRef<EventInfo | null>(null);

onMounted(() => void load());

function openEdit(ev: EventInfo) {
  select(ev.id);
  editing.value = ev;
}

async function saveEdit(id: number, name: string) {
  await rename(id, name);
  editing.value = null;
}

const MODE_LABELS: Record<EditorMode, string> = {
  map: "模式1·地图编辑",
  event: "模式3·事件编辑",
  database: "数据库",
};

const modeLabel = computed(() => MODE_LABELS[mode.value]);
const objectLabel = computed(() => {
  if (mode.value === "event") {
    return selected.value ? `当前事件：${selected.value.name}` : "未选中事件";
  }
  if (mode.value === "database") {
    const cat = DATABASE_CATEGORIES.find((c) => c.key === activeCategory.value);
    return `当前类目：${cat?.label ?? ""}`;
  }
  return "未选中地图";
});

/** 状态栏分格：地图信息与缩放（RMMV 式「001:MAP001 (17×13)」+「75%」），随地图数据落地。 */
const mapLabel = computed(() =>
  mode.value === "map" ? "地图数据未落地" : "",
);
const zoomLabel = computed(() => (mode.value === "map" ? "—" : ""));

const TOOL_LABELS: Record<string, string> = {
  "file.new": "新建工程",
  "file.open": "打开工程",
  "file.save": "保存工程",
  "file.deploy": "发布游戏",
  "edit.undo": "撤销",
  "edit.redo": "重做",
  "draw.grid": "显示网格",
  "draw.tileNames": "显示图块名称",
  "draw.characters": "显示角色",
  "draw.events": "显示事件",
  "draw.regionIds": "显示区域 ID",
  "draw.through": "显示通行限制",
  "zoom.in": "放大",
  "zoom.out": "缩小",
  "zoom.actual": "实际大小",
  "zoom.fit": "适应窗口",
  "tool.soundTest": "声音测试",
  "tool.charGen": "角色生成器",
  "tool.resource": "素材管理",
  "game.playtest": "测试游戏",
  "game.folder": "打开工程目录",
  "help.docs": "帮助文档",
  "help.about": "关于",
};

function onTool(key: string) {
  if (key === "database") {
    mode.value = "database";
    return;
  }
  if (key === "file.deploy") {
    ElMessage.info("发布功能开发中：将导出只读快照 DB + 素材 → 游戏包。");
    return;
  }
  ElMessage.info(`「${TOOL_LABELS[key] ?? key}」开发中。`);
}
</script>

<template>
  <div class="app-shell flex h-full flex-col text-sm">
    <MenuBar class="shrink-0" @switch-mode="mode = $event" @tool="onTool" />
    <EditorToolbar v-model="mode" @playtest="onTool('game.playtest')" @publish="onTool('file.deploy')" />

    <!-- 主体三区（蓝框）：外层横向 Splitter 切出三块绿色区域，lazy=拖动松手才生效，
         避免拖拽全程反复触发 Blockly 重排；左右两块设 min 防压缩（不再 collapsible）。 -->
    <el-splitter lazy class="min-h-0 flex-1">
      <!-- 第一区（绿）：内部纵向切为上下两块——上：模式3 = 积木分类，其余 = 图块板；下：地图列表 -->
      <el-splitter-panel size="240" min="180" max="420">
        <aside class="h-full bg-[var(--el-bg-color-page)]">
          <el-splitter layout="vertical" lazy class="h-full">
            <el-splitter-panel size="58%" min="160">
              <ToolboxPanel v-if="mode === 'event'" v-model="toolboxCategory" />
              <TileboardPanel v-else />
            </el-splitter-panel>
            <el-splitter-panel min="140">
              <MapListPanel />
            </el-splitter-panel>
          </el-splitter>
        </aside>
      </el-splitter-panel>

      <!-- 第二区：中央编辑区（地图预览 / 事件积木 / 数据库） -->
      <el-splitter-panel min="320">
        <main class="flex h-full min-w-0 flex-col bg-[var(--el-bg-color)]">
          <template v-if="mode === 'event'">
            <EventTabs
              :events="events"
              :current-id="selectedId"
              @select="select"
              @create="add"
              @remove="remove"
              @edit="openEdit"
            />
            <div class="min-h-0 flex-1">
              <BlockWorkspace
                v-if="selectedId !== null"
                :event-id="selectedId"
                @ready="blockWorkspace = $event"
              />
              <div
                v-else
                class="flex h-full flex-col items-center justify-center gap-3 text-neutral-400"
              >
                <span>还没有事件，点上方标签栏的「＋」新建，开始写剧情。</span>
                <el-button size="small" type="primary" @click="add">新建事件</el-button>
              </div>
            </div>
          </template>
          <div
            v-else-if="mode === 'map'"
            class="flex h-full items-center justify-center text-neutral-400"
          >
            地图预览（模式1）开发中：将提供 RMMV 式的图块刷与事件放置。
          </div>
          <div
            v-else
            class="flex h-full flex-col items-center justify-center gap-2 text-neutral-400"
          >
            <span class="text-base font-semibold text-neutral-500">
              数据库 · {{ DATABASE_CATEGORIES.find((c) => c.key === activeCategory)?.label }}
            </span>
            <span>积木化数据编辑视图开发中（功能对齐 RMMV 数据库）。</span>
          </div>
        </main>
      </el-splitter-panel>

      <!-- 第三区（绿）：模式3 = 积木调色板（所选分类的具体积木，点击加入画布）；
           数据库 = 类目侧栏；模式1 = 地图属性 -->
      <el-splitter-panel size="264" min="200" max="480">
        <aside class="flex h-full flex-col bg-[var(--el-bg-color-page)]">
          <BlockPalettePanel
            v-if="mode === 'event'"
            :category="toolboxCategory"
            :target="blockWorkspace"
          />
          <DatabasePanel
            v-else-if="mode === 'database'"
            :active="activeCategory"
            @select="activeCategory = $event"
          />
          <div v-else class="px-3 py-2">
            <div class="text-xs font-semibold text-neutral-500">地图属性</div>
            <p class="mt-2 text-xs leading-5 text-neutral-400">
              选中地图后在这里编辑宽度、高度、图块组与背景音乐（随地图数据落地）。
            </p>
          </div>
        </aside>
      </el-splitter-panel>
    </el-splitter>

    <StatusBar
      :mode-label="modeLabel"
      :object-label="objectLabel"
      :map-label="mapLabel"
      :zoom-label="zoomLabel"
    />

    <EventEditDialog :event="editing" @save="saveEdit" @close="editing = null" />
  </div>
</template>
