package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/components/chat"
	"github.com/oneo-me/onevra/source/components/command"
	"github.com/oneo-me/onevra/source/components/gesture"
	"github.com/oneo-me/onevra/source/components/shaders"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// CommandPaletteSpec 是 onevra 命令面板（<item> 子节点声明命令）。
// dialog 属性 + v-model（bool）以对话框呈现，否则内嵌视图；
// @activate 在命令被激活时携带 ID 触发。
func CommandPaletteSpec() ext.Spec {
	return ext.Spec{
		Tag:         "command-palette",
		Constructor: "command.CommandView/CommandDialog",
		Props: []ext.Prop{
			{Name: "dialog", Type: ext.Bool},
			{Name: "dialog-label", Type: ext.String},
			{Name: "placeholder", Type: ext.String},
			{Name: "search-label", Type: ext.String},
			{Name: "results-label", Type: ext.String},
			{Name: "empty-text", Type: ext.String},
			{Name: "loading-text", Type: ext.String},
			{Name: "expand-on-search", Type: ext.Bool},
			{Name: "loading", Type: ext.Bool},
			{Name: "error", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"activate"},
		Slots:  []string{"item"},
		Render: func(c *ui.Context, n *ext.Node) {
			children := n.SlotChildren("item")
			items := make([]command.Item, 0, len(children))
			for i, ch := range children {
				id := childID(ch, "item", i)
				item := command.Item{
					ID:          id,
					Title:       childStrOr(ch, "title", id),
					Description: childStr(ch, "description"),
					Group:       childStr(ch, "group"),
					Shortcut:    childStr(ch, "shortcut"),
					Keywords:    childStrings(ch, "keywords"),
					Disabled:    childBool(ch, "disabled"),
				}
				if name := childStr(ch, "icon"); name != "" {
					item.Icon = n.SVG("", name)
				}
				items = append(items, item)
			}
			root := ui.Box(c).Fill().MinWidth(0).MinHeight(0)
			state := ui.Local(root, "onevra.dsl.command", func() command.State {
				return command.State{}
			})
			opts := command.Options{
				SearchLabel:    n.Str("search-label"),
				Placeholder:    n.Str("placeholder"),
				ResultsLabel:   n.Str("results-label"),
				EmptyText:      n.Str("empty-text"),
				LoadingText:    n.Str("loading-text"),
				ExpandOnSearch: n.Bool("expand-on-search"),
				Loading:        n.Bool("loading"),
				Error:          n.Str("error"),
			}
			if n.HasEvent("activate") {
				opts.OnActivate = func(id string) { n.Emit("activate", id) }
			}
			if n.Bool("dialog") {
				open, ok := n.ModelPtr().(*bool)
				if !ok || open == nil {
					tmp := false
					open = &tmp
				}
				dlg := components.DialogOptions{Label: n.Str("dialog-label")}
				root.Children(func() {
					command.CommandDialog(c, open, state, items, opts, dlg)
				})
				return
			}
			root.Children(func() {
				command.CommandView(c, state, items, opts)
			})
		},
	}
}

// ConversationSpec 是 onevra 对话视图：有界高度的滚动容器，
// 用户上滚时暂停跟随，出现"跳到最新"按钮；子节点为对话内容。
func ConversationSpec() ext.Spec {
	return ext.Spec{
		Tag:         "conversation",
		Constructor: "chat.Conversation",
		Props: []ext.Prop{
			{Name: "jump-label", Type: ext.String},
		},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			root := ui.Box(c).FillWidth().Grow(1).MinHeight(0).MinWidth(0)
			state := ui.Local(root, "onevra.dsl.conversation", func() chat.ConversationState {
				return chat.ConversationState{}
			})
			label := n.Str("jump-label")
			if label == "" {
				label = "跳到最新"
			}
			root.Children(func() {
				chat.Conversation(c, state, label, func(cc *ui.Context) {
					if n.Children != nil {
						n.Children()
					}
				})
			})
		},
	}
}

// GestureSpec 是手势容器：把滚轮/触控板输入分类为平移与缩放。
// @pan 携带 (dx, dy)，@zoom 携带缩放倍率；只观察输入，不吞事件。
func GestureSpec() ext.Spec {
	return ext.Spec{
		Tag:         "gesture",
		Constructor: "gesture.Classify",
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
		Container: true,
		Events:    []string{"pan", "zoom"},
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.Box(c))
			if n.HasEvent("pan") || n.HasEvent("zoom") {
				el.HandleInput(func(ev ui.InputEvent) bool {
					g, ok := gesture.Classify(ev)
					if !ok {
						return false
					}
					switch g.Kind {
					case gesture.Pan:
						n.Emit("pan", float64(g.DX), float64(g.DY))
					case gesture.Zoom:
						n.Emit("zoom", g.Scale)
					}
					return false
				})
			}
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

// ShaderBackgroundSpec 是着色器背景（信号点阵）：填满父容器的
// GPU 环境背景，子节点渲染在其上。CPU 渲染器（含测试器）下退化为纯背景。
func ShaderBackgroundSpec() ext.Spec {
	return ext.Spec{
		Tag:         "shader-background",
		Constructor: "shaders.SignalField",
		Props: []ext.Prop{
			{Name: "color", Type: ext.Color},
			{Name: "accent", Type: ext.Color},
			{Name: "intensity", Type: ext.Float},
			{Name: "scale", Type: ext.Float},
			{Name: "still", Type: ext.Bool},
			{Name: "inert", Type: ext.Bool},
		},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			opts := shaders.Options{
				Color:     n.Color("color"),
				Accent:    n.Color("accent"),
				Intensity: float32(n.Float("intensity")),
				Scale:     float32(n.Float("scale")),
				Still:     n.Bool("still"),
				Inert:     n.Bool("inert"),
			}
			el := shaders.SignalField(c, opts)
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}
