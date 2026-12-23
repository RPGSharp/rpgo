// rpgo 玩家运行时（模板骨架）。
//
// MyGo 原生 UI + 官方 plugins/game：固定步长循环、每帧绘制。
// 这里先放一个可行的行走 demo，验证发布链路；正式版由 engine/ 的
// 事件解释器（engine/blockjson 解码出的 IR）驱动世界。
//
// 开发运行：go run ./cmd/player
// 发布打包时应使用 mygo 的打包链（见 docs/distribution.md）。
package main

import (
	"log"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/game"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	tile      = 48.0 // 一个地块的 DIP 尺寸
	heroSize  = 30.0
	moveSpeed = 3.0 // 每步（1/60 秒）移动的 DIP
)

// world 是游戏状态。将来替换为 engine.World + IR 指令执行。
type world struct {
	x, y float32 // 玩家位置（世界坐标）
}

func (w *world) Update(in *game.Input) {
	dx, dy := float32(0), float32(0)
	if in.Down(ui.KeyLeft) || in.Down(ui.KeyA) {
		dx -= moveSpeed
	}
	if in.Down(ui.KeyRight) || in.Down(ui.KeyD) {
		dx += moveSpeed
	}
	if in.Down(ui.KeyUp) || in.Down(ui.KeyW) {
		dy -= moveSpeed
	}
	if in.Down(ui.KeyDown) || in.Down(ui.KeyS) {
		dy += moveSpeed
	}
	w.x += dx
	w.y += dy
}

func (w *world) Draw(p *ui.Painter, r ui.Rect, _ float64) {
	grass := s.Hex("#3e7a3e")
	line := s.RGBA(255, 255, 255, 0.08)
	hero := s.Hex("#e8c34a")

	p.Fill(r, grass, 0)

	// 以相机中心铺网格，模拟无限地面。
	cx := float32(r.X) + float32(r.W)/2 - w.x
	cy := float32(r.Y) + float32(r.H)/2 - w.y
	startX := math.Floor((-float64(cx) - float64(r.W)/2) / tile)
	endX := math.Ceil((-float64(cx) + float64(r.W)) / tile)
	startY := math.Floor((-float64(cy) - float64(r.H)/2) / tile)
	endY := math.Ceil((-float64(cy) + float64(r.H)) / tile)
	for i := int64(startX); i <= int64(endX); i++ {
		x := cx + float32(i)*tile
		p.Line(x, float32(r.Y), x, float32(r.Y)+float32(r.H), 1, line)
	}
	for j := int64(startY); j <= int64(endY); j++ {
		y := cy + float32(j)*tile
		p.Line(float32(r.X), y, float32(r.X)+float32(r.W), y, 1, line)
	}

	// 玩家始终在中心。
	hx := cx
	hy := cy
	p.Fill(ui.Rect{X: hx - float32(heroSize)/2, Y: hy - float32(heroSize)/2, W: heroSize, H: heroSize}, hero, 4)
}

func main() {
	w := &world{}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "rpgo 玩家",
			Width:           960,
			Height:          640,
			BackgroundColor: "#3e7a3e",
			StateKey:        "player",
			Content: ui.View(func() {
				game.View(w).Style(s.Width(s.Fill), s.Height(s.Fill))
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
