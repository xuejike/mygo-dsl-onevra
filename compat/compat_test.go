package compat

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestCompatOverrides 验证导入 compat 后无前缀四标签指向 onevra 实现。
func TestCompatOverrides(t *testing.T) {
	for _, tag := range []string{"button", "switch", "tabs", "number-input"} {
		full := ext.Lookup("", tag)
		base := ext.LookupBase("", tag)
		if full == nil || base == nil {
			t.Fatalf("%s: 基础层或覆盖层缺失", tag)
		}
		if full == base {
			t.Errorf("%s: 覆盖层未生效", tag)
		}
		ov := ext.Lookup("onevra", tag)
		if ov == nil {
			t.Fatalf("onevra:%s 未注册", tag)
		}
		// 覆盖层与 onevra: 实现应为同一渲染函数
		if reflect.ValueOf(full.Render).Pointer() != reflect.ValueOf(ov.Render).Pointer() {
			t.Errorf("%s: 覆盖层应与 onevra: 实现一致", tag)
		}
	}
}

// switchVM 是开关测试的 ViewModel。
type switchVM struct {
	On bool
}

const switchSrc = `<template name="v">
  <switch v-model="on" label="开机自启" />
</template>`

// TestCompatSwitchLabelClick 验证 compat 外观：onevra 开关的文字标签可点击切换。
func TestCompatSwitchLabelClick(t *testing.T) {
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(switchSrc)}}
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
	// onevra 开关的文字标签可点击：点标签中心
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !vm.On {
		t.Fatal("点击文字标签应切换开关（onevra 外观）")
	}
}

// fakeComp 是测试用宿主 Go 组件（dsl.Register 全局注册）。
type fakeComp struct {
	Text string
}

func (f *fakeComp) Render(c *ui.Context) { ui.Text(c, f.Text) }

// TestWithoutGlobalsIgnoresCompat 验证 WithoutGlobals 只用基础层：
// compat 覆盖层与宿主全局 Go 组件都被忽略。
func TestWithoutGlobalsIgnoresCompat(t *testing.T) {
	// 基础层快照不受 compat 覆盖影响（ext 层断言）
	for _, tag := range []string{"button", "switch", "tabs", "number-input"} {
		base := ext.LookupBase("", tag)
		full := ext.Lookup("", tag)
		if base == full {
			t.Errorf("%s: 基础层不应等于覆盖层", tag)
		}
		if reflect.ValueOf(base.Render).Pointer() == reflect.ValueOf(full.Render).Pointer() {
			t.Errorf("%s: WithoutGlobals 应使用核心实现", tag)
		}
	}

	// 加载层断言：全局 Go 组件在 WithoutGlobals 下不可用
	dsl.Register(&fakeComp{Text: "宿主组件"})
	src := `<template name="v"><fake-comp text="你好" /></template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	if _, err := dsl.Load(fsys, []string{"v.mgv"}, dsl.WithLenient()); err != nil {
		t.Fatalf("常规加载应识别全局组件: %v", err)
	}
	_, err := dsl.Load(fsys, []string{"v.mgv"}, dsl.WithLenient(), dsl.WithoutGlobals())
	if err == nil || !strings.Contains(err.Error(), "未知组件") {
		t.Errorf("WithoutGlobals 应忽略全局组件，得到 %v", err)
	}
}