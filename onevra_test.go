package onevra

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

func TestNamespaceClaimed(t *testing.T) {
	if !ext.HasNamespace("onevra") {
		t.Fatal("onevra 命名空间应已声明")
	}
	for _, tag := range []string{"button", "switch", "tabs", "number-input"} {
		if ext.Lookup("onevra", tag) == nil {
			t.Errorf("onevra:%s 未注册", tag)
		}
	}
}

type switchVM struct {
	On bool
}

// TestOnevraTagAndTheme 验证 onevra: 标签渲染与 "onevra" 主题注册。
func TestOnevraTagAndTheme(t *testing.T) {
	src := `<template name="v" theme="onevra">
  <onevra:switch v-model="on" label="开机自启" />
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	vm := &switchVM{}
	doc, err := dsl.Load(fsys, []string{"v.mgv"}, dsl.WithViewModel("v", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "v") }, 300, 100)
	r, ok := tt.Find("开机自启")
	if !ok {
		t.Fatal("找不到开关标签")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !vm.On {
		t.Fatal("onevra:switch 标签点击应切换")
	}
}