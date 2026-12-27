<script setup lang="ts">
import { toolbox } from "../blocks/toolbox";

/**
 * 事件模式左上「积木分类」面板：纯选择器（v-model 分类名），
 * 具体积木由右列 BlockPalettePanel 渲染。分类数据复用
 * src/blocks/toolbox.ts，防止两处定义漂移。
 */
defineProps<{ modelValue: string }>();
const emit = defineEmits<{ "update:modelValue": [name: string] }>();

const categories = toolbox.contents;
</script>

<template>
  <section class="toolbox-panel min-h-0 flex-1 overflow-y-auto px-2 py-2">
    <div class="mb-2 px-1 text-xs font-semibold text-neutral-500">积木分类</div>
    <button
      v-for="cat in categories"
      :key="cat.name"
      class="mb-1 flex w-full items-center gap-2 rounded-md border px-3 py-2 text-left text-sm transition-colors"
      :class="
        modelValue === cat.name
          ? 'border-[var(--el-color-primary)] bg-[var(--el-color-primary-light-9)]'
          : 'border-neutral-200 hover:bg-neutral-100'
      "
      @click="emit('update:modelValue', cat.name)"
    >
      <span
        class="inline-block h-3 w-3 shrink-0 rounded-full"
        :style="{ background: cat.colour }"
      />
      <span>{{ cat.name }}</span>
    </button>
    <p class="mt-3 px-1 text-xs leading-5 text-neutral-400">
      点分类切换右列积木列表，点击或拖拽积木即可加入中间画布，画布内可拖拽拼合。
    </p>
  </section>
</template>

<style scoped>
/* 分类按钮是原生 <button>：点击后 DOM 焦点保留，再按任意键会触发
   :focus-visible 画出浏览器默认焦点环（本项目 WebKit 下呈红色）。
   选中态已由边框+底色表达，这里去掉多余的 outline。 */
.toolbox-panel button:focus,
.toolbox-panel button:focus-visible {
  outline: none;
}
</style>
