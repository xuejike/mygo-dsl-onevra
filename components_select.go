package onevra

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// boolPtr 返回 v-model 的 *bool；未绑定时返回帧内临时指针，
// 避免上游组件对 nil 解引用或断言 panic。
func boolPtr(n *ext.Node) *bool {
	if p, ok := n.ModelPtr().(*bool); ok && p != nil {
		return p
	}
	tmp := false
	return &tmp
}

// strPtr 返回 v-model 的 *string；未绑定时返回帧内临时指针。
func strPtr(n *ext.Node) *string {
	if p, ok := n.ModelPtr().(*string); ok && p != nil {
		return p
	}
	tmp := ""
	return &tmp
}

// float64Ptr 返回 v-model 的 *float64；未绑定时返回帧内临时指针。
func float64Ptr(n *ext.Node) *float64 {
	if p, ok := n.ModelPtr().(*float64); ok && p != nil {
		return p
	}
	tmp := 0.0
	return &tmp
}

// intPtr 返回 v-model 的 *int；未绑定时返回帧内临时指针。
func intPtr(n *ext.Node) *int {
	if p, ok := n.ModelPtr().(*int); ok && p != nil {
		return p
	}
	tmp := 0
	return &tmp
}

// timePtr 返回 v-model 的 *time.Time；未绑定时返回帧内临时指针。
func timePtr(n *ext.Node) *time.Time {
	if p, ok := n.ModelPtr().(*time.Time); ok && p != nil {
		return p
	}
	tmp := time.Time{}
	return &tmp
}

// colorPtr 返回 v-model 的 *ui.Color；未绑定时返回帧内临时指针。
func colorPtr(n *ext.Node) *ui.Color {
	if p, ok := n.ModelPtr().(*ui.Color); ok && p != nil {
		return p
	}
	tmp := ui.Color{}
	return &tmp
}

// CheckboxSpec onevra 复选框。
func CheckboxSpec() ext.Spec {
	return ext.Spec{
		Tag:         "checkbox",
		Constructor: "Checkbox",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.Checkbox(c, boolPtr(n), n.Str("label"))
		},
	}
}

// RadioSpec onevra 单选按钮（字符串值）。
func RadioSpec() ext.Spec {
	return ext.Spec{
		Tag:         "radio",
		Constructor: "Radio",
		Props: []ext.Prop{
			{Name: "value", Type: ext.String},
			{Name: "label", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.Radio(c, strPtr(n), n.Str("value"), n.Str("label"))
		},
	}
}

// SelectSpec onevra 下拉选择（字符串值）。
func SelectSpec() ext.Spec {
	return ext.Spec{
		Tag:         "select",
		Constructor: "Select",
		Props: []ext.Prop{
			{Name: "options", Type: ext.Strings},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Render: func(c *ui.Context, n *ext.Node) {
			parts := components.Select(c, strPtr(n))
			// 渲染选项
			options := n.Strings("options")
			parts.Popup(func(panel ui.Element) {
				for _, opt := range options {
					item := parts.Item(opt)
					item.Children(func() {
						components.Text(c, opt)
					})
				}
			})
		},
	}
}

// NativeSelectSpec onevra 原生选择器（操作系统菜单）。
func NativeSelectSpec() ext.Spec {
	return ext.Spec{
		Tag:         "native-select",
		Constructor: "NativeSelect",
		Props: []ext.Prop{
			{Name: "options", Type: ext.Strings},
			{Name: "disabled-options", Type: ext.Strings},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Render: func(c *ui.Context, n *ext.Node) {
			selected := strPtr(n)
			options := n.Strings("options")
			disabledSet := make(map[string]bool)
			for _, d := range n.Strings("disabled-options") {
				disabledSet[d] = true
			}
			nativeOpts := make([]components.NativeSelectOption[string], 0, len(options))
			for _, opt := range options {
				nativeOpts = append(nativeOpts, components.NativeSelectOption[string]{
					Value:    opt,
					Label:    opt,
					Disabled: disabledSet[opt],
				})
			}
			components.NativeSelect(c, selected, nativeOpts)
		},
	}
}

// SliderSpec onevra 滑块。
func SliderSpec() ext.Spec {
	return ext.Spec{
		Tag:         "slider",
		Constructor: "Slider",
		Props: []ext.Prop{
			{Name: "min", Type: ext.Float},
			{Name: "max", Type: ext.Float},
		},
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.Slider(c, float64Ptr(n), n.Float("min"), n.Float("max"))
		},
	}
}

// RatingSpec onevra 评分。
func RatingSpec() ext.Spec {
	return ext.Spec{
		Tag:         "rating",
		Constructor: "Rating",
		Props: []ext.Prop{
			{Name: "max", Type: ext.Int},
		},
		Models: []ext.Model{{Type: ext.ModelInt}},
		Render: func(c *ui.Context, n *ext.Node) {
			max := n.Int("max")
			if max == 0 {
				max = 5
			}
			components.Rating(c, intPtr(n), max)
		},
	}
}

// CalendarSpec onevra 日历。
func CalendarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "calendar",
		Constructor: "Calendar",
		Models:      []ext.Model{{Type: ext.ModelTime}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.Calendar(c, timePtr(n))
		},
	}
}

// CalendarPickerSpec onevra 日历选择器。
func CalendarPickerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "calendar-picker",
		Constructor: "CalendarPicker",
		Models:      []ext.Model{{Type: ext.ModelTime}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.CalendarPicker(c, timePtr(n))
		},
	}
}

// TimePickerSpec onevra 时间选择器。
func TimePickerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "time-picker",
		Constructor: "TimePicker",
		Models:      []ext.Model{{Type: ext.ModelTime}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.TimePicker(c, timePtr(n))
		},
	}
}

// ColorPickerSpec onevra 颜色选择器。
func ColorPickerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "color-picker",
		Constructor: "ColorPicker",
		Models:      []ext.Model{{Type: ext.ModelColor}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.ColorPicker(c, colorPtr(n))
		},
	}
}

// ColorViewSpec onevra 颜色视图。
func ColorViewSpec() ext.Spec {
	return ext.Spec{
		Tag:         "color-view",
		Constructor: "ColorView",
		Models:      []ext.Model{{Type: ext.ModelColor}},
		Render: func(c *ui.Context, n *ext.Node) {
			components.ColorView(c, colorPtr(n))
		},
	}
}
