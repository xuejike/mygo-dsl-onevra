// Package compat 保持旧外观：导入后无前缀的 button、switch、tabs、
// number-input 解析到 onevra 实现（进程级覆盖，只在导入时发生）。
// WithoutGlobals() 加载不受影响。
//
//	import _ "github.com/xuejike/mygo-dsl-onevra/compat"
package compat

import (
	onevra "github.com/xuejike/mygo-dsl-onevra"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

func init() {
	// 只覆盖核心库中已有的四个组件（button, switch, tabs, number-input）
	compatTags := map[string]bool{
		"button":       true,
		"switch":       true,
		"tabs":         true,
		"number-input": true,
	}
	for _, s := range onevra.Specs() {
		if !compatTags[s.Tag] {
			continue
		}
		if err := ext.Override("", s.Tag, s); err != nil {
			panic("mygo-dsl-onevra/compat: " + err.Error())
		}
	}
}