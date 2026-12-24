<script setup lang="ts">
import type { EditorMode } from "../mode";

/**
 * 菜单栏（对齐 RMMV 实机截图：文件/编辑/模式/绘图/缩放/工具/游戏/帮助）。
 * 只做入口与分发，具体动作由 App 处理；未实现项统一提示开发中。
 */
const emit = defineEmits<{
  switchMode: [mode: EditorMode];
  tool: [key: string];
}>();

function onSelect(index: string) {
  if (index === "mode.map") return emit("switchMode", "map");
  if (index === "mode.event") return emit("switchMode", "event");
  if (index === "tool.database") return emit("tool", "database");
  emit("tool", index);
}
</script>

<template>
  <el-menu
    class="menu-bar"
    mode="horizontal"
    :ellipsis="false"
    background-color="var(--el-bg-color)"
    text-color="var(--el-text-color-primary)"
    @select="onSelect"
  >
    <el-sub-menu index="file">
      <template #title>文件(F)</template>
      <el-menu-item index="file.new">新建工程…</el-menu-item>
      <el-menu-item index="file.open">打开工程…</el-menu-item>
      <el-menu-item index="file.save">保存工程(Ctrl+S)</el-menu-item>
      <el-menu-item index="file.deploy">发布游戏…</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="edit">
      <template #title>编辑(E)</template>
      <el-menu-item index="edit.undo">撤销(Ctrl+Z)</el-menu-item>
      <el-menu-item index="edit.redo">重做(Ctrl+Y)</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="mode">
      <template #title>模式(M)</template>
      <el-menu-item index="mode.map">地图编辑</el-menu-item>
      <el-menu-item index="mode.event">事件编辑</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="draw">
      <template #title>绘图(D)</template>
      <el-menu-item index="draw.grid">显示网格</el-menu-item>
      <el-menu-item index="draw.tileNames">显示图块名称</el-menu-item>
      <el-menu-item index="draw.characters">显示角色</el-menu-item>
      <el-menu-item index="draw.events">显示事件</el-menu-item>
      <el-menu-item index="draw.regionIds">显示区域 ID</el-menu-item>
      <el-menu-item index="draw.through">显示通行限制</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="zoom">
      <template #title>缩放(Z)</template>
      <el-menu-item index="zoom.in">放大</el-menu-item>
      <el-menu-item index="zoom.out">缩小</el-menu-item>
      <el-menu-item index="zoom.actual">实际大小</el-menu-item>
      <el-menu-item index="zoom.fit">适应窗口</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="tool">
      <template #title>工具(T)</template>
      <el-menu-item index="tool.database">数据库…</el-menu-item>
      <el-menu-item index="tool.soundTest">声音测试…</el-menu-item>
      <el-menu-item index="tool.charGen">角色生成器…</el-menu-item>
      <el-menu-item index="tool.resource">素材管理…</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="game">
      <template #title>游戏(G)</template>
      <el-menu-item index="game.playtest">测试游戏(F5)</el-menu-item>
      <el-menu-item index="game.folder">打开工程目录…</el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="help">
      <template #title>帮助(H)</template>
      <el-menu-item index="help.docs">帮助文档…</el-menu-item>
      <el-menu-item index="help.about">关于 rpgo…</el-menu-item>
    </el-sub-menu>
  </el-menu>
</template>

<style scoped>
/* 贴近 RMMV 的紧凑菜单栏：RMMV 顶级菜单没有下拉箭头，这里直接隐藏。
   注意两点：
   1. 分割线画在 ul 的 border-bottom(1px)，ul 高度是含边框的 border-box，
      标题绝不能再写死 height——超出内容盒 1px 会把分割线盖住
      （悬停时标题背景变实色，实测出现断线）。交给 EP 的 height:100%。
   2. 箭头隐藏后右侧不再需要留位，padding 恢复对称。 */
.menu-bar {
  height: 34px;
  font-size: 13px;
}
.menu-bar :deep(.el-sub-menu__title) {
  padding: 0 12px;
}
.menu-bar :deep(.el-sub-menu__icon-arrow) {
  display: none;
}
</style>
