<script setup lang="ts">
import { EDITOR_MODES, type EditorMode } from "../mode";

/**
 * 工具栏（对应 RMMV：模式按钮组 + 数据库等工具按钮 + 发布）。
 * 数据库在 RMMV 里是工具窗口而不是编辑模式，这里用按钮切换。
 */
const mode = defineModel<EditorMode>({ required: true });
const emit = defineEmits<{ playtest: []; publish: [] }>();

const MODE_VALUES: EditorMode[] = ["map", "event"];

function setMode(value: EditorMode | "quick") {
  mode.value = value === "quick" ? mode.value : value;
}

function toggleDatabase() {
  mode.value = mode.value === "database" ? "event" : "database";
}
</script>

<template>
  <header
    class="editor-toolbar flex shrink-0 items-center gap-3 border-b border-neutral-200 bg-[var(--el-bg-color)] px-3 py-1.5"
  >
    <el-button-group size="small">
      <el-button
        v-for="m in EDITOR_MODES"
        :key="m.value"
        :disabled="m.disabled"
        :type="MODE_VALUES.includes(mode) && m.value === mode ? 'primary' : 'default'"
        @click="setMode(m.value)"
      >
        {{ m.label }}
      </el-button>
    </el-button-group>
    <el-divider direction="vertical" />
    <el-button
      size="small"
      :type="mode === 'database' ? 'primary' : 'default'"
      @click="toggleDatabase"
    >
      数据库
    </el-button>
    <el-button size="small" @click="emit('playtest')">测试游戏</el-button>
    <div class="flex-1" />
    <el-button size="small" type="primary" plain @click="emit('publish')">
      发布游戏
    </el-button>
  </header>
</template>
