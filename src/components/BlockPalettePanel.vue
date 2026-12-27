<script setup lang="ts">
import * as Blockly from "blockly";
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { registerBlocks } from "../blocks/defs";
import { registerRenderer } from "../blocks/renderer";
import { toolbox } from "../blocks/toolbox";

/**
 * 事件模式右列「积木调色板」：显示左上角所选分类下的具体积木。
 * 实现：注入一个 Blockly 工作区（隐藏内置工具箱），用原生 flyout
 * 渲染分类内容。注意 **不能开 readOnly**——Blockly 构造 Options 时
 * readOnly 会连 toolbox/flyout 一起不创建，改用 `move.drag:false` 禁工作区平移；
 * 跨工作区拖拽 Blockly 不支持，由本组件自绘拖拽接管（见 onPalettePointerDown：
 * 捕获 pointerdown 阻止 Blockly 生成画布副本，幽灵块跟随指针，落到主画布
 * 即序列化追加），另保留 **点击积木 → 追加到主工作区视口中央** 的快捷路径
 * （均进主区撤销栈，触发 BlockWorkspace 防抖保存）。
 */
const props = defineProps<{
  /** 当前分类名（动作/控制…）。 */
  category: string;
  /** 主画布工作区（添加目标），未就绪时禁用。 */
  target: Blockly.WorkspaceSvg | null;
}>();

const host = ref<HTMLElement>();
let palette: Blockly.WorkspaceSvg | null = null;
let observer: ResizeObserver | null = null;
/** 连续添加时的错位量，避免积木完全叠合。 */
let cascade = 0;

// flyout 宽度只按内容计算，右侧会留一段工作区底色；
// 把画布底色与 flyout 底色调成同色（且不透明），整区视觉上铺满。
const paletteTheme = Blockly.Theme.defineTheme("rpgo-palette", {
  name: "rpgo-palette",
  base: Blockly.Themes.Classic,
  componentStyles: {
    workspaceBackgroundColour: "#f5f5f5",
    flyoutBackgroundColour: "#f5f5f5",
    flyoutOpacity: 1,
  },
});

onMounted(() => {
  registerBlocks();
  registerRenderer();
  palette = Blockly.inject(host.value!, {
    toolbox,
    renderer: "rpgo",
    theme: paletteTheme,
    trashcan: false,
    zoom: { controls: false, wheel: false },
    // 调色板只要 flyout，不需要工作区滚动条（溢出感的来源）；禁拖靠 move.drag。
    move: { drag: false, wheel: false, scrollbars: false },
  });
  palette.getToolbox()?.setVisible(false);
  palette.addChangeListener(onPaletteChange);
  observer = new ResizeObserver(() => {
    if (palette) Blockly.svgResize(palette);
  });
  observer.observe(host.value!);
  showCategory(props.category);
  host.value!.addEventListener("click", onBlockClick);
  host.value!.addEventListener("pointerdown", onPalettePointerDown, true);
});

function getFlyout(): Blockly.IFlyout | null {
  return palette?.getToolbox()?.getFlyout() ?? null;
}

function showCategory(name: string) {
  const flyout = getFlyout();
  const cat = toolbox.contents.find((c) => c.name === name);
  if (!flyout || !cat) return;
  cascade = 0;
  clearMainCanvas();
  flyout.show(cat.contents as unknown as Blockly.utils.toolbox.FlyoutDefinition);
}

/** 清空 palette 主画布上的顶层块（flyout 内积木属独立工作区，不在此列）。 */
function clearMainCanvas() {
  palette?.getTopBlocks(true).forEach((b) => b.dispose());
}

/**
 * 拖拽 flyout 积木时 Blockly 会在 palette 主画布生成跟随鼠标的副本，松手后残留
 * （表现为「多个同名积木、只显示部分」）。调色板只应存在于 flyout 内，故在拖拽
 * **结束**（BlockDrag.isStart=false，事件 workspaceId=被拖块所在工作区=palette）
 * 时清空主画布。不能在 create/拖拽中清，否则会打断正在进行的拖拽手势。
 */
function onPaletteChange(event: Blockly.Events.Abstract) {
  if (event.type !== Blockly.Events.BLOCK_DRAG) return;
  if ((event as Blockly.Events.BlockDrag).isStart) return;
  clearMainCanvas();
}

/**
 * 跨工作区拖拽（调色板 → 主画布）。Blockly 只支持同工作区拖拽，
 * 故在**捕获阶段**拦下 flyout 积木的 pointerdown：阻止 Blockly 在
 * palette 画布生成跟随副本（原 onPaletteChange 清理保留作兜底），
 * 由本组件画幽灵块跟随指针；松手落在主画布内即序列化 append 到落点。
 * 位移 < 5px 不算拖拽，走原点击添加路径。
 */
interface PaletteDrag {
  state: Blockly.serialization.blocks.State;
  block: Blockly.BlockSvg;
  /** 抓取点相对积木左上角的偏移，幽灵与落点都按它对齐。 */
  dx: number;
  dy: number;
  startX: number;
  startY: number;
  ghost: SVGSVGElement | null;
  moved: boolean;
}
let drag: PaletteDrag | null = null;
/** 拖拽松手处若与按下点同宿主，浏览器会补发 click；用时间窗抑制，避免重复添加。
 *  不能用布尔标志：松手在画布上时 click 根本不会来，标志会卡住吞掉下次正常点击。 */
let dragEndedAt = 0;

function onPalettePointerDown(e: PointerEvent) {
  if (e.button !== 0 || !props.target) return;
  const el = (e.target as Element).closest?.(".blocklyFlyout [data-id]");
  if (!el) return;
  const flyoutWs = getFlyout()?.getWorkspace();
  const block = flyoutWs?.getBlockById(el.getAttribute("data-id") ?? "") as
    | Blockly.BlockSvg
    | undefined;
  if (!block || block.isShadow()) return;
  const state = Blockly.serialization.blocks.save(block);
  if (!state) return;
  e.stopPropagation();
  const rect = block.getSvgRoot().getBoundingClientRect();
  drag = {
    state,
    block,
    dx: e.clientX - rect.left,
    dy: e.clientY - rect.top,
    startX: e.clientX,
    startY: e.clientY,
    ghost: null,
    moved: false,
  };
  window.addEventListener("pointermove", onDragMove);
  window.addEventListener("pointerup", onDragUp, { once: true });
}

function onDragMove(e: PointerEvent) {
  if (!drag) return;
  if (!drag.moved && Math.hypot(e.clientX - drag.startX, e.clientY - drag.startY) < 5) {
    return;
  }
  if (!drag.ghost) drag.ghost = makeGhost(drag.block);
  drag.ghost.style.left = `${e.clientX - drag.dx}px`;
  drag.ghost.style.top = `${e.clientY - drag.dy}px`;
  drag.moved = true;
}

/** 克隆整棵积木（含影子子块）到 body 上的固定定位 <svg> 当拖拽幽灵。 */
function makeGhost(block: Blockly.BlockSvg): SVGSVGElement {
  const NS = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(NS, "svg");
  const root = block.getSvgRoot();
  const r0 = root.getBoundingClientRect();
  svg.setAttribute("width", String(r0.width + 8));
  svg.setAttribute("height", String(r0.height + 8));
  svg.style.cssText =
    "position:fixed;z-index:10000;pointer-events:none;opacity:.85;overflow:visible";
  for (const child of block.getDescendants(true)) {
    const g = (child as Blockly.BlockSvg).getSvgRoot().cloneNode(true) as SVGGElement;
    const r = (child as Blockly.BlockSvg).getSvgRoot().getBoundingClientRect();
    // Blockly 中每个积木是独立 <g>（兄弟节点），按屏幕相对位移重摆即可拼回布局。
    g.setAttribute("transform", `translate(${r.left - r0.left},${r.top - r0.top})`);
    svg.appendChild(g);
  }
  svg.style.left = `${r0.left}px`;
  svg.style.top = `${r0.top}px`;
  document.body.appendChild(svg);
  return svg;
}

function onDragUp(e: PointerEvent) {
  window.removeEventListener("pointermove", onDragMove);
  const d = drag;
  drag = null;
  if (!d) return;
  d.ghost?.remove();
  if (!d.moved) return;
  dragEndedAt = Date.now();
  const target = props.target;
  if (!target || target.rendered === false) return;
  const rect = target.getInjectionDiv().getBoundingClientRect();
  if (e.clientX < rect.left || e.clientX > rect.right || e.clientY < rect.top || e.clientY > rect.bottom) {
    return;
  }
  const pos = Blockly.utils.svgMath.screenToWsCoordinates(
    target,
    new Blockly.utils.Coordinate(e.clientX - d.dx, e.clientY - d.dy),
  );
  d.state.x = pos.x;
  d.state.y = pos.y;
  Blockly.serialization.blocks.append(d.state, target, { recordUndo: true });
}

/** 点击 flyout 里的积木：复制进主工作区视口中央。 */
function onBlockClick(e: MouseEvent) {
  if (Date.now() - dragEndedAt < 300) return;
  const ws = palette;
  const target = props.target;
  if (!ws || !target || target.rendered === false) return;
  const el = (e.target as Element | null)?.closest?.("[data-id]");
  const flyoutWs = getFlyout()?.getWorkspace();
  const block = el && flyoutWs?.getBlockById(el.getAttribute("data-id") ?? "");
  if (!block || block.isShadow()) return;
  // 影子块写在 toolbox.ts 条目 state 里（v13 积木定义的 args0.shadow 不生效，
  // 见该文件注释），flyout 会实例化影子；save 默认即完整序列化，
  // 影子随 inputs[name].shadow 一起带出，append 到主工作区后引擎可解码。
  const state = Blockly.serialization.blocks.save(block);
  if (!state) return;
  const rect = target.getInjectionDiv().getBoundingClientRect();
  const center = Blockly.utils.svgMath.screenToWsCoordinates(
    target,
    new Blockly.utils.Coordinate(rect.left + rect.width / 2, rect.top + rect.height / 2),
  );
  state.x = center.x + cascade;
  state.y = center.y + cascade;
  cascade = (cascade + 24) % 120;
  Blockly.serialization.blocks.append(state, target, { recordUndo: true });
}

watch(
  () => props.category,
  (name) => showCategory(name),
);

onBeforeUnmount(() => {
  observer?.disconnect();
  observer = null;
  host.value?.removeEventListener("click", onBlockClick);
  host.value?.removeEventListener("pointerdown", onPalettePointerDown, true);
  window.removeEventListener("pointermove", onDragMove);
  window.removeEventListener("pointerup", onDragUp);
  drag?.ghost?.remove();
  drag = null;
  palette?.dispose();
  palette = null;
});
</script>

<template>
  <section class="block-palette flex min-h-0 flex-1 flex-col">
    <div class="palette-head shrink-0 px-2 pb-2 pt-2 text-xs font-semibold text-neutral-500">
      {{ category }} · 积木
    </div>
    <div ref="host" class="palette-host min-h-0 flex-1" />
  </section>
</template>

<style scoped>
/* 标题与积木区之间的分割线。用 --el-border-color（#dcdfe6）而非 lighter：
   flyout 底色是 #f5f5f5，lighter(#ebeef5) 只差 6 级几乎看不见。 */
.palette-head {
  border-bottom: 1px solid var(--el-border-color);
}
/* 调色板只要 flyout，背景保持素色、去掉画布网格感。
   顶部留 2px 间隙，确保 flyout 不压住标题分割线。 */
.palette-host {
  width: 100%;
  margin-top: 2px;
}
</style>
