<script setup lang="ts">
/**
 * 左下「地图树」面板（对齐 RMMV 实机截图：工程名根节点 + 地图条目）。
 * 地图数据表（maps/tilesets）落地后在这里渲染树。
 */
</script>

<template>
  <section
    class="map-list flex h-full min-h-0 flex-col px-3 py-2"
  >
    <header class="shrink-0 text-xs font-semibold text-neutral-500">
      地图列表
    </header>
    <div class="mt-1 min-h-0 flex-1 overflow-y-auto">
      <p class="text-xs leading-5 text-neutral-400">
        地图数据表开发中。落地后此处显示 RMMV 式的地图树
        （工程名根节点 + 区域文件夹 + 地图条目），双击地图进入
        「模式1·地图编辑」。
      </p>
    </div>
  </section>
</template>
