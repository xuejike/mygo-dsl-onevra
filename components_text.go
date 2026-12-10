package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TextBoxSpec 是 onevra 文本输入框。
func TextBoxSpec() ext.Spec {
	return ext.Spec{
		Tag:         "text-box",
		Constructor: "TextBox",
		Props: []ext.Prop{
			{Name: "multiline", Type: ext.Bool},
			{Name: "read-only", Type: ext.Bool},
			{Name: "placeholder", Type: ext.String},
			{Name: "lines", Type: ext.Int},
			{Name: "password", Type: ext.Bool},
			{Name: "padding", Type: ext.FloatList},
			{Name: "gap", Type: ext.Float},
			{Name: "grow", Type: ext.Float},
			{Name: "fill", Type: ext.Bool},
			{Name: "width", Type: ext.Float},
			{Name: "height", Type: ext.Float},
			{Name: "radius", Type: ext.Float},
			{Name: "background", Type: ext.Color},
			{Name: "border", Type: ext.Color},
			{Name: "tooltip", Type: ext.String},
			{Name: "disabled", Type: ext.Bool},
			{Name: "hidden", Type: ext.Bool},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			opts := components.TextBoxOptions{
				Multiline: n.Bool("multiline"),
				ReadOnly:  n.Bool("read-only"),
			}
			el := components.TextBox(c, ptr, opts)
			// 应用额外属性
			if ph := n.Str("placeholder"); ph != "" {
				el.Placeholder(ph)
			}
			if lines := n.Int("lines"); lines > 0 {
				el.Lines(lines, lines)
			}
			if n.Bool("password") {
				el.Password()
			}
			n.Layout(el)
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

// TagInputSpec 是 onevra 标签输入。
func TagInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tag-input",
		Constructor: "TagInput",
		Props: []ext.Prop{
			{Name: "padding", Type: ext.FloatList},
			{Name: "gap", Type: ext.Float},
			{Name: "grow", Type: ext.Float},
			{Name: "fill", Type: ext.Bool},
			{Name: "width", Type: ext.Float},
			{Name: "height", Type: ext.Float},
			{Name: "radius", Type: ext.Float},
			{Name: "background", Type: ext.Color},
			{Name: "border", Type: ext.Color},
			{Name: "tooltip", Type: ext.String},
			{Name: "disabled", Type: ext.Bool},
			{Name: "hidden", Type: ext.Bool},
		},
		Models: []ext.Model{{Type: ext.ModelStrings}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *[]string
			if p, ok := n.ModelPtr().(*[]string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := []string{}
				ptr = &tmp
			}
			components.TagInput(c, ptr)
		},
	}
}

// TextSpec 是 onevra 文本。
func TextSpec() ext.Spec {
	return ext.Spec{
		Tag:         "text",
		Constructor: "Text",
		Props: []ext.Prop{
			{Name: "font-size", Type: ext.Float},
			{Name: "color", Type: ext.Color},
			{Name: "bold", Type: ext.Bool},
			{Name: "italic", Type: ext.Bool},
			{Name: "single-line", Type: ext.Bool},
			{Name: "padding", Type: ext.FloatList},
			{Name: "gap", Type: ext.Float},
			{Name: "grow", Type: ext.Float},
			{Name: "fill", Type: ext.Bool},
			{Name: "width", Type: ext.Float},
			{Name: "height", Type: ext.Float},
			{Name: "radius", Type: ext.Float},
			{Name: "background", Type: ext.Color},
			{Name: "border", Type: ext.Color},
			{Name: "tooltip", Type: ext.String},
			{Name: "disabled", Type: ext.Bool},
			{Name: "hidden", Type: ext.Bool},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			el := components.Text(c, n.Text)
			if fs := n.Float("font-size"); fs > 0 {
				el.FontSize(float32(fs))
			}
			if color := n.Color("color"); color != (ui.Color{}) {
				el.TextColor(color)
			}
			if n.Bool("bold") {
				el.Bold()
			}
			if n.Bool("italic") {
				el.Italic()
			}
			if n.Bool("single-line") {
				el.SingleLine()
			}
			n.Layout(el.Element)
		},
	}
}

// RichTextSpec 是 onevra 富文本。
func RichTextSpec() ext.Spec {
	return ext.Spec{
		Tag:         "rich-text",
		Constructor: "RichText",
		Props: []ext.Prop{
			{Name: "spans", Type: ext.List},
			{Name: "padding", Type: ext.FloatList},
			{Name: "gap", Type: ext.Float},
			{Name: "grow", Type: ext.Float},
			{Name: "fill", Type: ext.Bool},
			{Name: "width", Type: ext.Float},
			{Name: "height", Type: ext.Float},
			{Name: "radius", Type: ext.Float},
			{Name: "background", Type: ext.Color},
			{Name: "border", Type: ext.Color},
			{Name: "tooltip", Type: ext.String},
			{Name: "disabled", Type: ext.Bool},
			{Name: "hidden", Type: ext.Bool},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			// :spans 动态绑定，渲染期从 Props 取 ui.Span 数组
			var spans []ui.Span
			if v := n.Prop("spans"); v != nil {
				if arr, ok := v.([]ui.Span); ok {
					spans = arr
				}
			}
			components.RichText(c, spans...)
		},
	}
}
