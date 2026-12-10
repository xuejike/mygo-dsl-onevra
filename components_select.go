package onevra

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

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
			label := n.Str("label")
			checked := n.ModelPtr().(*bool)
			components.Checkbox(c, checked, label)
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
			value := n.Str("value")
			label := n.Str("label")
			selected := n.ModelPtr().(*string)
			components.Radio(c, selected, value, label)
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
			selected := n.ModelPtr().(*string)
			parts := components.Select(c, selected)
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
			value := n.ModelPtr().(*float64)
			lo := n.Float("min")
			hi := n.Float("max")
			components.Slider(c, value, lo, hi)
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
			value := n.ModelPtr().(*int)
			max := n.Int("max")
			if max == 0 {
				max = 5
			}
			components.Rating(c, value, max)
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
			value := n.ModelPtr().(*time.Time)
			components.Calendar(c, value)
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
			value := n.ModelPtr().(*time.Time)
			components.CalendarPicker(c, value)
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
			value := n.ModelPtr().(*time.Time)
			components.TimePicker(c, value)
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
			value := n.ModelPtr().(*ui.Color)
			components.ColorPicker(c, value)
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
			value := n.ModelPtr().(*ui.Color)
			components.ColorView(c, value)
		},
	}
}
