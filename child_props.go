package onevra

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// 本文件提供槽子节点（ext.Child）属性读取辅助函数。
// 槽子节点不是注册组件，静态属性不做类型转换：数字、布尔、数组都以
// 字符串形式到达；动态属性（:attr="expr"）则是求值后的 Go 值。

// childStr 返回子节点字符串属性，未设置时返回空串。
func childStr(ch *ext.Child, name string) string {
	switch v := ch.Props[name].(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", v)
	}
}

// childStrOr 返回子节点字符串属性，未设置或为空时返回 def。
func childStrOr(ch *ext.Child, name, def string) string {
	if s := childStr(ch, name); s != "" {
		return s
	}
	return def
}

// childFloat 返回子节点数值属性，未设置或解析失败时返回 def。
func childFloat(ch *ext.Child, name string, def float64) float64 {
	switch v := ch.Props[name].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f
		}
	}
	return def
}

// childBool 返回子节点布尔属性：无值属性与 "true"/"1" 为真，
// "false"/"0" 为假，未设置为假。
func childBool(ch *ext.Child, name string) bool {
	switch v := ch.Props[name].(type) {
	case bool:
		return v
	case string:
		switch strings.TrimSpace(v) {
		case "", "true", "1":
			return true
		}
	case float64:
		return v != 0
	case int:
		return v != 0
	}
	return false
}

// childColor 返回子节点颜色属性：支持动态 ui.Color 与静态 #hex 字符串，
// 未设置或非法时返回零值。
func childColor(ch *ext.Child, name string) ui.Color {
	switch v := ch.Props[name].(type) {
	case ui.Color:
		return v
	case string:
		if c, ok := parseHexColor(v); ok {
			return c
		}
	}
	return ui.Color{}
}

// parseHexColor 安全解析 #rgb/#rgba/#rrggbb/#rrggbbaa（ui.Hex 对非法输入会 panic）。
func parseHexColor(s string) (ui.Color, bool) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	switch len(h) {
	case 3, 4, 6, 8:
	default:
		return ui.Color{}, false
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return ui.Color{}, false
		}
	}
	return ui.Hex(s), true
}

// splitList 把静态字符串按逗号/空白拆成字段。
func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
}

// childFloats 返回子节点数值数组属性：动态 [1,2] 或静态 "1 2"/"1,2"。
func childFloats(ch *ext.Child, name string) []float64 {
	switch v := ch.Props[name].(type) {
	case []float64:
		return v
	case []any:
		out := make([]float64, 0, len(v))
		for _, e := range v {
			switch num := e.(type) {
			case float64:
				out = append(out, num)
			case float32:
				out = append(out, float64(num))
			case int:
				out = append(out, float64(num))
			case int64:
				out = append(out, float64(num))
			case string:
				if f, err := strconv.ParseFloat(strings.TrimSpace(num), 64); err == nil {
					out = append(out, f)
				}
			}
		}
		return out
	case string:
		fields := splitList(v)
		out := make([]float64, 0, len(fields))
		for _, f := range fields {
			if num, err := strconv.ParseFloat(f, 64); err == nil {
				out = append(out, num)
			}
		}
		return out
	}
	return nil
}

// childStrings 返回子节点字符串数组属性：动态 ["a","b"] 或静态 "a b"/"a,b"。
func childStrings(ch *ext.Child, name string) []string {
	switch v := ch.Props[name].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			out = append(out, fmt.Sprintf("%v", e))
		}
		return out
	case string:
		return splitList(v)
	}
	return nil
}

// childID 返回子节点标识：优先 id 属性，其次裁剪后的文本内容，
// 最后回退 prefix-序号。onevra 的数据类组件（honeycomb、card-stack、
// chart、graph 等）都以它作为条目 ID。
func childID(ch *ext.Child, prefix string, i int) string {
	if id := strings.TrimSpace(ch.ID); id != "" {
		return id
	}
	if text := strings.TrimSpace(ch.Text); text != "" {
		return text
	}
	return prefix + "-" + strconv.Itoa(i+1)
}
