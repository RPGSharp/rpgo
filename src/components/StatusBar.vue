<script setup lang="ts">
/**
 * 状态栏（对齐 RMMV 实机截图）：底部按竖线分成若干格——
 * 当前模式、当前对象、地图信息（如「001:MAP001 (17×13)」）、缩放比例。
 */
const props = defineProps<{
  modeLabel: string;
  objectLabel: string;
  mapLabel: string;
  zoomLabel: string;
}>();
</script>

<template>
  <footer
    class="status-bar flex h-7 shrink-0 items-stretch border-t border-neutral-200 bg-[var(--el-fill-color-lighter)] text-xs text-neutral-500"
  >
    <span class="status-cell w-44 px-3">{{ props.modeLabel }}</span>
    <span class="status-cell flex-1 px-3">{{ props.objectLabel }}</span>
    <span class="status-cell w-56 justify-center">{{ props.mapLabel }}</span>
    <span class="status-cell w-20 justify-center">{{ props.zoomLabel }}</span>
    <span class="status-cell w-52 justify-end px-3"
      >改动自动保存到工程数据库</span
    >
  </footer>
</template>

<style scoped>
.status-cell {
  display: flex;
  align-items: center;
  overflow: hidden;
  white-space: nowrap;
}
.status-cell + .status-cell {
  border-left: 1px solid var(--el-border-color-lighter);
}
</style>
