package main

import (
	"log"

	"github.com/egoist/mygo"
	"rpgo/project"
)

func main() {
	// Project 是暴露给前端的编辑数据服务（mygo generate 生成 TS 绑定）。
	mygo.Bind(project.New())

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "rpgo 编辑器",
			Width:           1280,
			Height:          800,
			MinWidth:        900,
			MinHeight:       600,
			BackgroundColor: "light-dark(#f6f7f9, #0f1115)",
			StateKey:        "editor",
			// dev 时加载 devUrl，打包后加载嵌入的 frontendDist（见 mygo.config.ts）。
			URL: "/",
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
