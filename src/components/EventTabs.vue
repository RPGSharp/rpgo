<script setup lang="ts">
import type { EventInfo } from "../mygo";

/**
 * 中央编辑区顶部的事件标签页（替代原顶栏 + 右侧事件列表）：
 * 单击切换事件（= 切换画布内容）；＋ 新建；× 删除；双击标签名弹出编辑模态框。
 * 只做导航，不渲染内容面板（积木画布在标签下方）。
 */
const props = defineProps<{
  events: readonly EventInfo[];
  currentId: number | null;
}>();
const emit = defineEmits<{
  select: [id: number];
  create: [];
  remove: [ev: EventInfo];
  edit: [ev: EventInfo];
}>();

function findEvent(name: string | number): EventInfo | undefined {
  return props.events.find((ev) => ev.id === name);
}
</script>

<template>
  <section class="event-tabs shrink-0 px-2 pt-2">
    <el-tabs
      :model-value="props.currentId ?? undefined"
      type="card"
      editable
      class="event-tabs-widget"
      @tab-change="(name: string | number) => { const ev = findEvent(name); if (ev) emit('select', ev.id); }"
      @tab-add="emit('create')"
      @tab-remove="(name: string | number) => { const ev = findEvent(name); if (ev) emit('remove', ev); }"
    >
      <el-tab-pane
        v-for="ev in props.events"
        :key="ev.id"
        :name="ev.id"
        :label="ev.name"
      >
        <template #label>
          <span title="双击编辑事件属性" @dblclick="emit('edit', ev)">
            {{ ev.name }}
          </span>
        </template>
      </el-tab-pane>
    </el-tabs>
  </section>
</template>

<style scoped>
/* 标签只作导航：隐藏 el-tabs 的内容区，并把标签头压矮。 */
.event-tabs-widget :deep(.el-tabs__content) {
  display: none;
}
.event-tabs-widget :deep(.el-tabs__nav-wrap) {
  margin-bottom: 0;
}
</style>
