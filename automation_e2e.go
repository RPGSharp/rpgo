//go:build e2e

// 仅 e2e 构建包含自动化插件（mygo build -tags=e2e）：
// 运行 MYGO_AUTOMATION=/tmp/rpgo.sock <binary> 即可用 mygo-automation 驱动/截图。
package main

import _ "github.com/egoist/mygo/plugins/automation"
