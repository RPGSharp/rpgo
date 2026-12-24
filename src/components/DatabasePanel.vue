<script setup lang="ts">
import { DATABASE_CATEGORIES } from "../mode";

/**
 * 数据库模式右侧的类目侧栏（对应 RMMV 数据库窗口的左侧菜单）。
 * 选中类目后中央区域将提供积木化的数据编辑视图。
 */
const props = defineProps<{ active: string }>();
const emit = defineEmits<{ select: [key: string] }>();
</script>

<template>
  <section class="database-panel flex h-full flex-col">
    <header class="shrink-0 px-3 py-2 text-xs font-semibold text-neutral-500">
      数据库
    </header>
    <nav class="min-h-0 flex-1 overflow-y-auto px-2 pb-2">
      <div
        v-for="cat in DATABASE_CATEGORIES"
        :key="cat.key"
        class="cursor-pointer rounded-md px-2 py-1.5 text-sm"
        :class="
          cat.key === props.active
            ? 'bg-[var(--el-color-primary-light-9)] text-[var(--el-color-primary)]'
            : 'hover:bg-neutral-200/60'
        "
        @click="emit('select', cat.key)"
      >
        {{ cat.label }}
      </div>
    </nav>
    <p class="px-3 py-2 text-[11px] leading-4 text-neutral-400">
      数据条目上限、右键复制/粘贴、备注区等功能对齐 RMMV 数据库，开发中。
    </p>
  </section>
</template>
