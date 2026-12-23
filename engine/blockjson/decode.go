// Package blockjson 把 Blockly 工作区的序列化 JSON 解码为引擎的事件 IR。
//
// 边界（见架构决策）：Blockly 只是编辑器视图，本包是它与 Go 运行时的
// 唯一接触面。这里不 import mygo，也不依赖 Blockly 的 code generators；
// 积木类型必须与 src/blocks/defs.ts 里的定义一一对应，新增积木两边同步。
//
// 序列化契约（Blockly v13，实测于编辑器写回的 blocks_json）：
//
//	{"meta":{"name":"rpgo-events","version":1},
//	 "blocks":{"languageVersion":0,"blocks":[
//	   {"type":"…","id":"…","fields":{…},
//	    "inputs":{"NAME":{"block":{…嵌套的子积木对象…}}},
//	    "next":{"block":{…下一条语句…}}}
//	 ]}}
package blockjson

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Node 是一条已解码的指令。
type Node struct {
	// Op 是引擎指令名（如 "move"、"dialog"），不是积木类型名。
	Op string
	// Params 是指令参数（number/string/bool）。
	Params map[string]any
	// Stacks 是语句子栈（如 "body"），按执行顺序排列。
	Stacks map[string][]Node
}

type workspaceState struct {
	Meta struct {
		Name    string `json:"name"`
		Version int    `json:"version"`
	} `json:"meta"`
	Blocks struct {
		Blocks []blockJSON `json:"blocks"`
	} `json:"blocks"`
}

type connection struct {
	Block *blockJSON `json:"block"`
}

type blockJSON struct {
	ID     string                     `json:"id"`
	Type   string                     `json:"type"`
	Fields map[string]json.RawMessage `json:"fields"`
	Inputs map[string]connection      `json:"inputs"`
	Next   *connection                `json:"next"`
}

// Decode 解码工作区 JSON，返回按顶层积木排列顺序展平的指令序列
// （每条顶层栈的语句依次出现；嵌套结构在 Node.Stacks 里）。
// 空串返回空列表。未知积木类型或缺失的必填输入会报错。
func Decode(blocksJSON string) ([]Node, error) {
	if strings.TrimSpace(blocksJSON) == "" {
		return nil, nil
	}
	var state workspaceState
	if err := json.Unmarshal([]byte(blocksJSON), &state); err != nil {
		return nil, fmt.Errorf("解析工作区 JSON: %w", err)
	}
	if state.Meta.Name != "" && state.Meta.Name != "rpgo-events" {
		return nil, fmt.Errorf("未知积木格式: %q", state.Meta.Name)
	}

	var out []Node
	for i := range state.Blocks.Blocks {
		seq, err := sequence(&state.Blocks.Blocks[i])
		if err != nil {
			return nil, err
		}
		out = append(out, seq...)
	}
	return out, nil
}

// sequence 沿 next 链把一条语句栈解码为 []Node。
func sequence(b *blockJSON) ([]Node, error) {
	var out []Node
	for b != nil {
		node, err := decodeBlock(b)
		if err != nil {
			return nil, err
		}
		if node.Op != "" {
			out = append(out, node)
		}
		if b.Next != nil {
			b = b.Next.Block
		} else {
			b = nil
		}
	}
	return out, nil
}

func decodeBlock(b *blockJSON) (Node, error) {
	switch b.Type {
	case "rpgo_move":
		n, err := numberInput(b, "STEPS")
		if err != nil {
			return Node{}, err
		}
		return Node{Op: "move", Params: map[string]any{"steps": n}}, nil
	case "rpgo_dialog":
		text, err := stringField(b, "TEXT")
		if err != nil {
			return Node{}, err
		}
		return Node{Op: "dialog", Params: map[string]any{"text": text}}, nil
	case "rpgo_wait":
		sec, err := numberInput(b, "SECONDS")
		if err != nil {
			return Node{}, err
		}
		return Node{Op: "wait", Params: map[string]any{"seconds": sec}}, nil
	case "rpgo_repeat":
		times, err := numberInput(b, "TIMES")
		if err != nil {
			return Node{}, err
		}
		body, err := statementInput(b, "SUBSTACK")
		if err != nil {
			return Node{}, err
		}
		return Node{Op: "repeat", Params: map[string]any{"times": times}, Stacks: map[string][]Node{"body": body}}, nil
	case "rpgo_if_key":
		key, err := stringField(b, "KEY")
		if err != nil {
			return Node{}, err
		}
		body, err := statementInput(b, "SUBSTACK")
		if err != nil {
			return Node{}, err
		}
		return Node{Op: "if_key", Params: map[string]any{"key": key}, Stacks: map[string][]Node{"body": body}}, nil
	case "math_number", "text":
		return Node{}, fmt.Errorf("积木 %s (%s) 不应作为语句出现", b.Type, b.ID)
	default:
		return Node{}, fmt.Errorf("未知积木类型 %q (id %s)", b.Type, b.ID)
	}
}

func statementInput(b *blockJSON, name string) ([]Node, error) {
	in, ok := b.Inputs[name]
	if !ok || in.Block == nil {
		return nil, nil // 空子栈合法
	}
	return sequence(in.Block)
}

func numberInput(b *blockJSON, name string) (float64, error) {
	v, err := valueInput(b, name)
	if err != nil {
		return 0, err
	}
	switch v := v.(type) {
	case float64:
		return v, nil
	case string:
		var f float64
		if _, err := fmt.Sscanf(v, "%g", &f); err != nil {
			return 0, fmt.Errorf("积木 %s 的输入 %s 不是数字: %q", b.ID, name, v)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("积木 %s 的输入 %s 缺少数字值", b.ID, name)
	}
}

// valueInput 解码一个值输入：math_number/text 取其字段标量。
func valueInput(b *blockJSON, name string) (any, error) {
	in, ok := b.Inputs[name]
	if !ok || in.Block == nil {
		return nil, fmt.Errorf("积木 %s 缺少输入 %s", b.ID, name)
	}
	vb := in.Block
	switch vb.Type {
	case "math_number":
		return scalarFloat(vb.Fields["NUM"])
	case "text":
		return scalarString(vb.Fields["TEXT"])
	default:
		return nil, fmt.Errorf("暂不支持的表达式积木 %q (id %s)", vb.Type, vb.ID)
	}
}

func stringField(b *blockJSON, name string) (string, error) {
	raw, ok := b.Fields[name]
	if !ok {
		return "", fmt.Errorf("积木 %s (%s) 缺少字段 %s", b.Type, b.ID, name)
	}
	return scalarString(raw)
}

// scalarFloat 取字段数字值；Blockly 常把数字存成字符串（"1.5"）。
func scalarFloat(raw json.RawMessage) (float64, error) {
	raw = unwrapScalar(raw)
	if len(raw) == 0 {
		return 0, fmt.Errorf("字段为空")
	}
	if raw[0] == '"' {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return 0, err
		}
		var f float64
		if _, err := fmt.Sscanf(v, "%g", &f); err != nil {
			return 0, fmt.Errorf("%q 不是数字", v)
		}
		return f, nil
	}
	var f float64
	err := json.Unmarshal(raw, &f)
	return f, err
}

// scalarString 取字段字符串值；数字也接受并转为字符串。
func scalarString(raw json.RawMessage) (string, error) {
	raw = unwrapScalar(raw)
	if len(raw) == 0 {
		return "", fmt.Errorf("字段为空")
	}
	var v string
	if err := json.Unmarshal(raw, &v); err == nil {
		return v, nil
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return fmt.Sprint(f), nil
	}
	return "", fmt.Errorf("字段不是字符串: %s", raw)
}

// unwrapScalar 兼容 {"value": ...} 包装（旧版编码）。
func unwrapScalar(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	var wrapped struct {
		Value json.RawMessage `json:"value"`
	}
	if json.Unmarshal(raw, &wrapped) == nil && len(wrapped.Value) > 0 {
		return wrapped.Value
	}
	return raw
}
