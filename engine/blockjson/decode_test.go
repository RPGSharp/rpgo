package blockjson

import (
	"encoding/json"
	"testing"
)

// fixture 按 Blockly v13 serialization 的真实形状手写（子积木内联嵌套，
// 与编辑器实际写回的 blocks_json 同构）：
// 顶层两条栈；第二条是 repeat 嵌套 if_key + move。
const fixture = `{
  "meta": { "name": "rpgo-events", "version": 1 },
  "blocks": {
    "languageVersion": 0,
    "blocks": [
      { "id": "a1", "type": "rpgo_dialog", "fields": { "TEXT": "冒险开始了" },
        "next": { "block": { "id": "a2", "type": "rpgo_wait",
          "inputs": { "SECONDS": { "block": { "id": "n1", "type": "math_number", "fields": { "NUM": "1.5" } } } } } } },
      { "id": "b1", "type": "rpgo_repeat",
        "inputs": {
          "TIMES": { "block": { "id": "n2", "type": "math_number", "fields": { "NUM": 4 } } },
          "SUBSTACK": { "block": { "id": "b2", "type": "rpgo_if_key", "fields": { "KEY": "left" },
            "inputs": { "SUBSTACK": { "block": { "id": "b3", "type": "rpgo_move",
              "inputs": { "STEPS": { "block": { "id": "n3", "type": "math_number", "fields": { "NUM": "2" } } } } } } } } }
        } }
    ]
  }
}`

func TestDecodeFixture(t *testing.T) {
	nodes, err := Decode(fixture)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("顶层指令数 = %d, want 3: %v", len(nodes), dump(t, nodes))
	}

	dialog := nodes[0]
	if dialog.Op != "dialog" || dialog.Params["text"] != "冒险开始了" {
		t.Errorf("nodes[0] = %+v, want dialog 冒险开始了", dialog)
	}
	wait := nodes[1]
	if wait.Op != "wait" || wait.Params["seconds"] != 1.5 {
		t.Errorf("nodes[1] = %+v, want wait 1.5", wait)
	}
	rep := nodes[2]
	if rep.Op != "repeat" || rep.Params["times"] != float64(4) {
		t.Errorf("nodes[2] = %+v, want repeat 4", rep)
	}
	body := rep.Stacks["body"]
	if len(body) != 1 || body[0].Op != "if_key" || body[0].Params["key"] != "left" {
		t.Fatalf("repeat.body = %v, want [if_key left]", dump(t, body))
	}
	inner := body[0].Stacks["body"]
	if len(inner) != 1 || inner[0].Op != "move" || inner[0].Params["steps"] != float64(2) {
		t.Fatalf("if_key.body = %v, want [move 2]", dump(t, inner))
	}
}

// realCapture 是编辑器（Blockly 13.5.1）经 automation 写回 SQLite 的真实样本。
const realCapture = `{
  "meta": { "name": "rpgo-events", "version": 1 },
  "blocks": { "languageVersion": 0, "blocks": [
    { "type": "rpgo_dialog", "id": "BopDr", "x": 120, "y": 120, "fields": { "TEXT": "端到端测试" } },
    { "type": "rpgo_repeat", "id": "0zW", "x": 120, "y": 200, "inputs": {
        "TIMES": { "block": { "type": "math_number", "id": "sh1", "fields": { "NUM": "10" } } },
        "SUBSTACK": { "block": { "type": "rpgo_if_key", "id": "sEH", "fields": { "KEY": "left" },
          "inputs": { "SUBSTACK": { "block": { "type": "rpgo_move", "id": "6bF",
            "inputs": { "STEPS": { "block": { "type": "math_number", "id": "sh2", "fields": { "NUM": "3" } } } } } } } } } } }
  ] }
}`

func TestDecodeRealCapture(t *testing.T) {
	nodes, err := Decode(realCapture)
	if err != nil {
		t.Fatalf("Decode(真实样本): %v", err)
	}
	if len(nodes) != 2 || nodes[0].Op != "dialog" || nodes[1].Op != "repeat" {
		t.Fatalf("nodes = %v", dump(t, nodes))
	}
	if nodes[1].Params["times"] != float64(10) {
		t.Errorf("repeat.times = %v, want 10", nodes[1].Params["times"])
	}
}

func TestDecodeEmpty(t *testing.T) {
	for _, in := range []string{"", "  ", "\n"} {
		nodes, err := Decode(in)
		if err != nil || nodes != nil {
			t.Errorf("Decode(%q) = %v, %v; want nil, nil", in, nodes, err)
		}
	}
}

func TestDecodeRejectsUnknownBlock(t *testing.T) {
	bad, _ := json.Marshal(map[string]any{
		"meta":   map[string]any{"name": "rpgo-events", "version": 1},
		"blocks": map[string]any{"languageVersion": 0, "blocks": []any{map[string]any{"id": "x", "type": "rpgo_fly"}}},
	})
	if _, err := Decode(string(bad)); err == nil {
		t.Fatal("未知积木应报错")
	}
}

func TestDecodeRejectsMissingNumber(t *testing.T) {
	bad, _ := json.Marshal(map[string]any{
		"meta":   map[string]any{"name": "rpgo-events", "version": 1},
		"blocks": map[string]any{"languageVersion": 0, "blocks": []any{map[string]any{"id": "x", "type": "rpgo_move"}}},
	})
	if _, err := Decode(string(bad)); err == nil {
		t.Fatal("缺少数字输入应报错")
	}
}

func dump(t *testing.T, nodes []Node) string {
	t.Helper()
	b, _ := json.Marshal(nodes)
	return string(b)
}
