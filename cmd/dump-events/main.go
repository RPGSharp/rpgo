// dump-events 是开发检查工具：读取编辑器 SQLite 里的事件积木 JSON，
// 用 engine/blockjson 解码为 IR 并打印，验证 前端→存储→引擎 链路。
//
//	go run ./cmd/dump-events [事件ID]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"rpgo/engine/blockjson"
)

type event struct {
	ID         int64
	Name       string
	BlocksJSON string
}

func main() {
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, ".config", "rpgo", "rpgo.db")
	if p := os.Getenv("RPGO_DB"); p != "" {
		dbPath = p
	}
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开数据库失败:", err)
		os.Exit(1)
	}
	var events []event
	db.Order("sort_order").Find(&events)
	if len(events) == 0 {
		fmt.Println("（没有事件）")
		return
	}
	for _, ev := range events {
		if len(os.Args) > 1 && fmt.Sprint(ev.ID) != os.Args[1] {
			continue
		}
		fmt.Printf("── 事件 %d %q\n", ev.ID, ev.Name)
		nodes, err := blockjson.Decode(ev.BlocksJSON)
		if err != nil {
			fmt.Println("  解码失败:", err)
			continue
		}
		if len(nodes) == 0 {
			fmt.Println("  （空）")
		}
		for _, n := range nodes {
			printNode(n, "  ")
		}
	}
}

func printNode(n blockjson.Node, indent string) {
	params, _ := json.Marshal(n.Params)
	fmt.Printf("%s%s %s\n", indent, n.Op, params)
	for name, stack := range n.Stacks {
		fmt.Printf("%s  %s:\n", indent, name)
		for _, c := range stack {
			printNode(c, indent+"    ")
		}
	}
}
