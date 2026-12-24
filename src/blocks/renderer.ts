import * as Blockly from "blockly";

const { blockRendering, thrasos } = Blockly;
const { ConstantProvider, InputRow } = blockRendering;

// blockRendering 以值形式导出这些类，取实例类型供签名标注用。
type ConstantProviderT = InstanceType<typeof ConstantProvider>;
type RenderInfoT = InstanceType<typeof thrasos.RenderInfo>;
type InputRowT = InstanceType<typeof InputRow>;

/**
 * 自定义渲染器「rpgo」：在 thrasos（v13 默认）基础上修两处 C 形积木的缝隙，
 * 让子积木像 Scratch 那样与父块严丝合缝。对照实验：标准 controls_repeat_ext
 * 在默认渲染器下同样有这两处缝，不是本项目积木定义的锅：
 *
 * 1. 横向 4px 缝：语句行高度 = 子块 height + STATEMENT_BOTTOM_SPACER，
 *    而子块底边线在 height - NOTCH_HEIGHT 处（底部榫舌占 4px），
 *    父块腔底因此比子块底线低 4px，只有榫舌那一小段连着。
 *    把 SPACER 调成 -NOTCH_HEIGHT：腔底贴住子块底线，榫舌插进底臂里。
 * 2. 右侧悬空：块宽只取自身各行宽度，子块更宽时会悬出底臂右缘。
 *    在 computeBounds_ 里把块宽撑到至少包住语句行的子块
 *    （Scratch 的 C 形块整体就是随最宽子块加宽的矩形，头部行同样拉宽）。
 *    注意必须改 this.width 而不是只拉语句行：底行路径按块宽闭合，
 *    只拉语句行会让路径收笔变成斜穿块体的对角线（实测踩坑）。
 */
class RpgoConstants extends ConstantProvider {
  override init(): void {
    super.init();
    this.STATEMENT_BOTTOM_SPACER = -this.NOTCH_HEIGHT;
  }
}

class RpgoRenderInfo extends thrasos.RenderInfo {
  protected override computeBounds_(): void {
    super.computeBounds_();
    let needed = 0;
    for (const row of this.rows) {
      if (row.hasStatement) {
        const inputRow = row as InputRowT;
        needed = Math.max(
          needed,
          this.startX + inputRow.statementEdge + inputRow.connectedBlockWidths,
        );
      }
    }
    if (needed > this.width) {
      this.width = needed;
      this.widthWithChildren = Math.max(this.widthWithChildren, needed);
    }
  }
}

class RpgoRenderer extends thrasos.Renderer {
  protected override makeConstants_(): ConstantProviderT {
    return new RpgoConstants();
  }
  protected override makeRenderInfo_(block: Blockly.BlockSvg): RenderInfoT {
    return new RpgoRenderInfo(this, block);
  }
}

let registered = false;

/** 注册渲染器；BlockWorkspace 注入时用 renderer: "rpgo"。 */
export function registerRenderer(): void {
  if (registered) return;
  registered = true;
  Blockly.registry.register(Blockly.registry.Type.RENDERER, "rpgo", RpgoRenderer);
}
