<script setup lang="ts">
import * as Blockly from "blockly";
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { ElMessage } from "element-plus";
import { Project } from "../mygo";
import { registerBlocks } from "../blocks/defs";
import { toolbox } from "../blocks/toolbox";
import { loadWorkspace, saveWorkspace } from "../blocks/serialize";

/**
 * 全编辑器共享的单个工作区：切换事件 = save(旧) → load(新)。
 * 变更防抖写回 SQLite（events.blocks_json）。见架构决策。
 */
const props = defineProps<{ eventId: number }>();

const host = ref<HTMLElement>();
let workspace: Blockly.WorkspaceSvg | null = null;
let loadedId: number | null = null;
let suppressEvents = false;
let pendingTimer: ReturnType<typeof setTimeout> | null = null;

onMounted(async () => {
  registerBlocks();
  workspace = Blockly.inject(host.value!, {
    toolbox,
    grid: { spacing: 24, length: 3, colour: "#c9c9d2", snap: true },
    zoom: { controls: true, wheel: true, startScale: 0.9 },
    trashcan: true,
  });
  // 调试句柄：控制台/自动化脚本可拿到当前工作区。
  (window as unknown as Record<string, unknown>).__rpgoWorkspace = workspace;
  workspace.addChangeListener((event) => {
    if (suppressEvents || !event.recordUndo) return;
    scheduleSave();
  });
  await openEvent(props.eventId);
});

async function openEvent(id: number) {
  const ws = workspace;
  if (!ws || loadedId === id) return;
  await flushSave();
  let json = "";
  try {
    json = await Project.loadBlocks(id);
  } catch (err) {
    ElMessage.error(`加载事件失败: ${String(err)}`);
    return;
  }
  suppressEvents = true;
  loadWorkspace(json, ws);
  suppressEvents = false;
  loadedId = id;
}

function scheduleSave() {
  if (pendingTimer !== null) clearTimeout(pendingTimer);
  pendingTimer = setTimeout(() => void flushSave(), 500);
}

async function flushSave() {
  if (pendingTimer !== null) {
    clearTimeout(pendingTimer);
    pendingTimer = null;
  }
  if (!workspace || loadedId === null) return;
  try {
    await Project.saveBlocks(loadedId, saveWorkspace(workspace));
  } catch (err) {
    ElMessage.error(`保存事件失败: ${String(err)}`);
  }
}

watch(
  () => props.eventId,
  (id) => void openEvent(id),
);

onBeforeUnmount(() => {
  void flushSave();
  workspace?.dispose();
  workspace = null;
  loadedId = null;
});
</script>

<template>
  <div ref="host" class="blockly-host" />
</template>
