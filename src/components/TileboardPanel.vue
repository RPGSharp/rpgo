<script setup lang="ts">
import { computed, ref } from "vue";

/**
 * 左上「图块板」面板：上下布局。
 * 顶部上下两层（用户纠正，不做左右同排）：
 *   第一行 = 独立的添加按钮块（右端对齐）；其下 = 标签块。
 *   标签按 A→Z 添加，删除后空位优先补回（补位后按字母序插回原位），满 26 个（含 Z）隐藏按钮；
 *   默认只有 A（仅剩 1 个标签时不可删除）；标签多时自动换行（瀑布流）。
 * 下方 = 当前选中图层的图块页（素材入库后显示可绘制图块）。
 * el-tabs 只当导航用（内容区隐藏），pane 显式 closable 即可脱离 editable 渲染 ×。
 */
const LETTERS = [..."ABCDEFGHIJKLMNOPQRSTUVWXYZ"];

const layers = ref<string[]>(["A"]);
const activeLayer = ref("A");

/** 26 个字母用尽即满（此时 Z 必在），不再允许添加。 */
const canAdd = computed(() => layers.value.length < LETTERS.length);
/** 仅 1 个标签时不允许删除。 */
const canClose = computed(() => layers.value.length > 1);
/** 补位优先：取第一个未占用的字母（A、C、D 时补 B，补完才轮到 E）。 */
const nextLetter = computed(() => LETTERS.find((ch) => !layers.value.includes(ch)));

function addLayer() {
  const letter = nextLetter.value;
  if (!letter) return;
  layers.value = [...layers.value, letter].sort();
  activeLayer.value = letter;
}

function removeLayer(name: string) {
  layers.value = layers.value.filter((ch) => ch !== name);
  if (activeLayer.value === name) activeLayer.value = layers.value[0] ?? "A";
}
</script>

<template>
  <section class="tileboard flex h-full min-h-0 flex-col">
    <!-- 顶部上下两层：第一行右端是独立添加按钮块，其下为标签块 -->
    <div class="tile-head shrink-0">
      <div class="flex justify-end px-1">
        <el-button
          v-if="canAdd"
          class="tile-add"
          size="small"
          title="添加图层标签"
          @click="addLayer"
        >
          ＋
        </el-button>
      </div>
      <el-tabs
        v-model="activeLayer"
        type="card"
        class="tile-tabs"
        @tab-remove="removeLayer"
      >
        <el-tab-pane
          v-for="layer in layers"
          :key="layer"
          :label="layer"
          :name="layer"
          :closable="canClose"
        />
      </el-tabs>
    </div>

    <!-- 内容区：当前图层的图块页占位 -->
    <div
      class="tile-content flex min-h-0 flex-1 flex-col items-center justify-center px-3 text-center text-xs leading-5 text-neutral-400"
    >
      <span>图层 {{ activeLayer }}</span>
      <span>图块组与素材入库后，此页显示可绘制的图块，</span>
      <span>配合「模式1·地图编辑」在地图预览上刷图块。</span>
    </div>
  </section>
</template>

<style scoped>
/* el-tabs 仅作导航：隐藏内容区。卡片式 header 默认写死 height:40px，
   标签换行后必须放开，否则多出的行向上溢出。 */
.tile-tabs :deep(.el-tabs__header) {
  margin: 0;
  padding: 0 2px;
  height: auto;
}
.tile-tabs :deep(.el-tabs__content) {
  display: none;
}
/* 瀑布流：标签行自动换行；换行后 EP 不会判定 is-scrollable，
   这里仍兜底隐藏左右滚箭并放开裁剪。 */
.tile-tabs :deep(.el-tabs__nav) {
  flex-wrap: wrap;
  white-space: normal;
}
.tile-tabs :deep(.el-tabs__nav-wrap) {
  overflow: visible;
}
.tile-tabs :deep(.el-tabs__nav-next),
.tile-tabs :deep(.el-tabs__nav-prev) {
  display: none;
}
/* 添加按钮独占顶部一行，右端对齐 */
.tile-add {
  margin: 2px 0;
}
.tile-content {
  border-top: 1px solid var(--el-border-color-lighter);
}
</style>
