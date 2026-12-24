<script setup lang="ts">
import * as Blockly from "blockly";
import { shallowRef, watch } from "vue";
import { toolbox } from "../blocks/toolbox";

/**
 * 右侧积木分类面板：替代 Blockly 内置工具箱条。
 * 分类数据复用 src/blocks/toolbox.ts 的 JSON；点击分类直接驱动
 * Blockly 自己的 flyout 弹出（flyout 挂在画布容器里，位置/动画原生）。
 * 注意 v13 工具箱 flyout 的 autoClose=false：弹出后保持展开（Scratch 式），
 * 再点同一分类收起；点画布不会自动关，属 Blockly 标准行为。
 */
const props = defineProps<{ workspace: Blockly.WorkspaceSvg | null }>();

const categories = toolbox.contents;
const active = shallowRef<number | null>(null);

// 工作区卸载（无选中事件/切模式）后 flyout 已不存在，清掉高亮。
watch(
  () => props.workspace,
  (ws) => {
    if (!ws) active.value = null;
  },
);

function getFlyout(): Blockly.IFlyout | null {
  return props.workspace?.getToolbox()?.getFlyout() ?? null;
}

function toggle(i: number) {
  const flyout = getFlyout();
  const cat = categories[i];
  if (!flyout || !cat) return;
  if (active.value === i && flyout.isVisible()) {
    flyout.hide();
    active.value = null;
    return;
  }
  flyout.show(cat.contents as unknown as Blockly.utils.toolbox.FlyoutDefinition);
  active.value = i;
}
</script>

<template>
  <section class="toolbox-panel min-h-0 flex-1 overflow-y-auto px-2 py-2">
    <div class="mb-2 px-1 text-xs font-semibold text-neutral-500">积木分类</div>
    <button
      v-for="(cat, i) in categories"
      :key="cat.name"
      class="mb-1 flex w-full items-center gap-2 rounded-md border px-3 py-2 text-left text-sm transition-colors"
      :class="
        active === i && props.workspace
          ? 'border-[var(--el-color-primary)] bg-[var(--el-color-primary-light-9)]'
          : 'border-neutral-200 hover:bg-neutral-100'
      "
      :disabled="!props.workspace"
      @click="toggle(i)"
    >
      <span
        class="inline-block h-3 w-3 shrink-0 rounded-full"
        :style="{ background: cat.colour }"
      />
      <span>{{ cat.name }}</span>
    </button>
    <p class="mt-3 px-1 text-xs leading-5 text-neutral-400">
      点分类弹出积木列表，拖进中间画布即可拼代码。
    </p>
  </section>
</template>
