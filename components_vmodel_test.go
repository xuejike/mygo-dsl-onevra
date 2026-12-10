package onevra

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestVModelBridges 回归：ModelFloat 绑定为 *float64，
// split / image-compare 需桥接为上游要求的 *float32（曾因裸断言 panic）。
func TestVModelBridges(t *testing.T) {
	t.Run("split v-model float64", func(t *testing.T) {
		spec := SplitSpec()
		ratio := 120.0
		n := &ext.Node{
			Tag:    "onevra:split",
			Props:  map[string]any{},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelFloat, Ptr: &ratio}},
			Slots: map[string][]*ext.Child{
				"first":  {{Tag: "first", Props: map[string]any{}, Text: "左"}},
				"second": {{Tag: "second", Props: map[string]any{}, Text: "右"}},
			},
		}
		tt := ui.NewTester(func(c *ui.Context) { spec.Render(c, n) }, 400, 200)
		tt.Frame()
	})

	t.Run("image-compare v-model float64", func(t *testing.T) {
		spec := ImageCompareSpec()
		pos := 40.0
		n := &ext.Node{
			Tag:    "onevra:image-compare",
			Props:  map[string]any{},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelFloat, Ptr: &pos}},
			Slots: map[string][]*ext.Child{
				"before": {{Tag: "before", Props: map[string]any{}, Text: "前"}},
				"after":  {{Tag: "after", Props: map[string]any{}, Text: "后"}},
			},
		}
		tt := ui.NewTester(func(c *ui.Context) { spec.Render(c, n) }, 300, 200)
		tt.Frame()
	})
}

// TestNoVModelNoPanic 回归：未绑定 v-model 时使用帧内临时值，
// 不得 panic（曾因裸类型断言 nil 崩溃）。
func TestNoVModelNoPanic(t *testing.T) {
	cases := []struct {
		name string
		spec ext.Spec
		node *ext.Node
	}{
		{"checkbox", CheckboxSpec(), &ext.Node{Tag: "onevra:checkbox", Props: map[string]any{"label": "选项"}}},
		{"switch", SwitchSpec(), &ext.Node{Tag: "onevra:switch", Props: map[string]any{"label": "开关"}}},
		{"radio", RadioSpec(), &ext.Node{Tag: "onevra:radio", Props: map[string]any{"value": "a", "label": "甲"}}},
		{"select", SelectSpec(), &ext.Node{Tag: "onevra:select", Props: map[string]any{"options": []string{"a", "b"}}}},
		{"slider", SliderSpec(), &ext.Node{Tag: "onevra:slider", Props: map[string]any{"min": 0.0, "max": 10.0}}},
		{"rating", RatingSpec(), &ext.Node{Tag: "onevra:rating", Props: map[string]any{"max": 5}}},
		{"calendar", CalendarSpec(), &ext.Node{Tag: "onevra:calendar", Props: map[string]any{}}},
		{"calendar-picker", CalendarPickerSpec(), &ext.Node{Tag: "onevra:calendar-picker", Props: map[string]any{}}},
		{"time-picker", TimePickerSpec(), &ext.Node{Tag: "onevra:time-picker", Props: map[string]any{}}},
		{"color-picker", ColorPickerSpec(), &ext.Node{Tag: "onevra:color-picker", Props: map[string]any{}}},
		{"color-view", ColorViewSpec(), &ext.Node{Tag: "onevra:color-view", Props: map[string]any{}}},
		{"collapsible", CollapsibleSpec(), &ext.Node{Tag: "onevra:collapsible", Props: map[string]any{"label": "折叠"}, Children: func() {}}},
		{"dialog", DialogSpec(), &ext.Node{Tag: "onevra:dialog", Props: map[string]any{"label": "对话框"}, Children: func() {}}},
		{"alert-dialog", AlertDialogSpec(), &ext.Node{Tag: "onevra:alert-dialog", Props: map[string]any{"title": "警告", "message": "内容"}}},
		{"popover", PopoverSpec(), &ext.Node{Tag: "onevra:popover", Props: map[string]any{},
			Slots:    map[string][]*ext.Child{"anchor": {{Tag: "anchor", Props: map[string]any{}, Text: "锚"}}},
			Children: func() {}}},
		{"tree-item", TreeItemSpec(), &ext.Node{Tag: "onevra:tree-item", Props: map[string]any{"label": "节点"}, Children: func() {}}},
		{"tabs", TabsSpec(), &ext.Node{Tag: "onevra:tabs", Props: map[string]any{"labels": []string{"A", "B"}}, Children: func() {}}},
		{"number-input", NumberInputSpec(), &ext.Node{Tag: "onevra:number-input", Props: map[string]any{"min": 0.0, "max": 10.0}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				tc.spec.Render(c, tc.node)
			}, 400, 300)
			tt.Frame()
		})
	}
}
