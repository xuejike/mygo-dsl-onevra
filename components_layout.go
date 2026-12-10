package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// AccordionSpec onevra 手风琴。
func AccordionSpec() ext.Spec {
	return ext.Spec{
		Tag:         "accordion",
		Constructor: "Accordion",
		Slots:       []string{"accordion-item"},
		Render: func(c *ui.Context, n *ext.Node) {
			components.Accordion(c, func(group *components.AccordionGroup) {
				items := n.SlotChildren("accordion-item")
				for _, item := range items {
					label := item.Props["label"].(string)
					// 暂时使用 nil 作为 open 指针，后续可扩展
					group.Item(label, nil, func() {
						if item.Render != nil {
							item.Render()
						}
					})
				}
			})
		},
	}
}

// CollapsibleSpec onevra 可折叠面板。
func CollapsibleSpec() ext.Spec {
	return ext.Spec{
		Tag:         "collapsible",
		Constructor: "Collapsible",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "arrow-position", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			open := boolPtr(n)
			arrowPos := n.Str("arrow-position")
			opts := components.CollapsibleOptions{}
			switch arrowPos {
			case "left":
				opts.ArrowPosition = components.ArrowLeft
			default:
				opts.ArrowPosition = components.ArrowRight
			}
			components.Collapsible(c, label, open, opts, func() {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}

// SplitSpec onevra 分割面板。
func SplitSpec() ext.Spec {
	return ext.Spec{
		Tag:         "split",
		Constructor: "Split",
		Props: []ext.Prop{
			{Name: "vertical", Type: ext.Bool},
			{Name: "first-min", Type: ext.Float},
			{Name: "second-min", Type: ext.Float},
		},
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Slots:  []string{"first", "second"},
		Render: func(c *ui.Context, n *ext.Node) {
			// ModelFloat 绑定为 *float64，上游 Split 需要 *float32：桥接并回写
			model, _ := n.ModelPtr().(*float64)
			var size float32
			if model != nil {
				size = float32(*model)
			}
			vertical := n.Bool("vertical")
			firstMin := n.Float("first-min")
			secondMin := n.Float("second-min")
			opts := components.SplitOptions{}
			if vertical {
				opts.Orientation = components.Vertical
			}
			if firstMin > 0 {
				opts.FirstMin = float32(firstMin)
			}
			if secondMin > 0 {
				opts.SecondMin = float32(secondMin)
			}
			first := n.Slot("first")
			second := n.Slot("second")
			firstFn := func() {}
			if first != nil {
				firstFn = first
			}
			secondFn := func() {}
			if second != nil {
				secondFn = second
			}
			components.Split(c, &size, firstFn, secondFn, opts)
			if model != nil {
				*model = float64(size)
			}
		},
	}
}

// ScrollViewSpec onevra 滚动视图。
func ScrollViewSpec() ext.Spec {
	return ext.Spec{
		Tag:         "scroll-view",
		Constructor: "ScrollView",
		Props: []ext.Prop{
			{Name: "axes", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			axes := n.Str("axes")
			opts := components.ScrollViewOptions{}
			switch axes {
			case "horizontal":
				opts.Axes = components.ScrollHorizontal
			case "both":
				opts.Axes = components.ScrollBoth
			default:
				opts.Axes = components.ScrollVertical
			}
			el := components.ScrollView(c, opts)
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

// ScrollEdgeBarSpec onevra 滚动边缘栏。
func ScrollEdgeBarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "scroll-edge-bar",
		Constructor: "ScrollEdgeBar",
		Props: []ext.Prop{
			{Name: "style", Type: ext.String},
			{Name: "bottom", Type: ext.Bool},
			{Name: "height", Type: ext.Float},
			{Name: "inset", Type: ext.Float},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			style := n.Str("style")
			bottom := n.Bool("bottom")
			height := n.Float("height")
			inset := n.Float("inset")
			opts := components.ScrollEdgeBarOptions{}
			switch style {
			case "soft":
				opts.Style = components.ScrollEdgeSoft
			default:
				opts.Style = components.ScrollEdgeGlass
			}
			if bottom {
				opts.Bottom = true
			}
			if height > 0 {
				opts.Height = float32(height)
			}
			if inset > 0 {
				opts.Inset = float32(inset)
			}
			components.ScrollEdgeBar(c, opts, func() {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}
