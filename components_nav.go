package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// IconButtonSpec 是 onevra 图标按钮（style: plain/toolbar/compact）。
func IconButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "icon-button",
		Constructor: "IconButton",
		Props: []ext.Prop{
			{Name: "icon", Type: ext.String},
			{Name: "label", Type: ext.String},
			{Name: "style", Type: ext.String},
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
		Events: []string{"click"},
		Render: func(c *ui.Context, n *ext.Node) {
			var icon *ui.SVG
			if name := n.Str("icon"); name != "" {
				icon = n.SVG("", name)
			}
			style := components.IconButtonPlain
			switch n.Str("style") {
			case "toolbar":
				style = components.IconButtonToolbar
			case "compact":
				style = components.IconButtonCompact
			}
			el := n.Layout(components.IconButton(c, icon, n.Str("label"), style))
			if n.HasEvent("click") {
				el.OnClick(func() { n.Emit("click") })
			}
		},
	}
}

// ToggleButtonSpec 是 onevra 切换按钮。
func ToggleButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "toggle-button",
		Constructor: "ToggleButton",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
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
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			el := n.Layout(components.ToggleButton(c, ptr, n.Str("label")))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

// HoldToConfirmSpec 是 onevra 长按确认按钮。
func HoldToConfirmSpec() ext.Spec {
	return ext.Spec{
		Tag:         "hold-to-confirm",
		Constructor: "HoldToConfirm",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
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
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"confirm"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			ctrl := components.HoldToConfirm(c, ptr, n.Str("label"))
			// 长按完成时触发 confirm 事件
			if ctrl.Changed() && n.HasEvent("confirm") {
				n.Emit("confirm")
			}
		},
	}
}

// MenuSpec 是 onevra 菜单按钮（<menu-item> 子节点）。
func MenuSpec() ext.Spec {
	return ext.Spec{
		Tag:         "menu",
		Constructor: "MenuButton",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "variant", Type: ext.String},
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
		Slots:     []string{"menu-item", "menu-separator"},
		Container: true,
		Events:    []string{"select"},
		Render: func(c *ui.Context, n *ext.Node) {
			variant := components.ButtonPrimary
			switch n.Str("variant") {
			case "outline":
				variant = components.ButtonOutline
			case "secondary":
				variant = components.ButtonSecondary
			case "ghost":
				variant = components.ButtonGhost
			}
			btn := components.Button(c, n.Str("label"), variant)
			components.MenuButton(c, btn, func(m *components.Menu) {
				for _, ch := range n.OrderedChildren {
					switch ch.Tag {
					case "menu-item":
						text := ch.Text
						it := m.Item(text)
						if v, ok := ch.Props["disabled"].(bool); ok && v {
							it.Disabled(true)
						}
						if it.Chosen() && n.HasEvent("select") {
							n.Emit("select", text)
						}
					case "menu-separator":
						m.Separator()
					}
				}
			})
		},
	}
}

// ContextMenuSpec 是 onevra 右键菜单（<anchor> 槽 + <menu-item> 子节点）。
func ContextMenuSpec() ext.Spec {
	return ext.Spec{
		Tag:         "context-menu",
		Constructor: "ContextMenu",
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
		Slots:     []string{"anchor", "menu-item", "menu-separator"},
		Container: true,
		Events:    []string{"select"},
		Render: func(c *ui.Context, n *ext.Node) {
			// anchor 槽渲染为触发区域
			anchorChildren := n.SlotChildren("anchor")
			if len(anchorChildren) == 0 {
				return
			}
			// 渲染 anchor 内容为触发元素
			anchor := ui.Box(c)
			anchor.Children(func() {
				for _, ch := range anchorChildren {
					if ch.Render != nil {
						ch.Render()
					}
				}
			})
			components.ContextMenu(c, anchor, func(m *components.Menu) {
				for _, ch := range n.OrderedChildren {
					switch ch.Tag {
					case "menu-item":
						text := ch.Text
						it := m.Item(text)
						if v, ok := ch.Props["disabled"].(bool); ok && v {
							it.Disabled(true)
						}
						if it.Chosen() && n.HasEvent("select") {
							n.Emit("select", text)
						}
					case "menu-separator":
						m.Separator()
					}
				}
			})
		},
	}
}

// BreadcrumbsSpec 是 onevra 面包屑导航。
func BreadcrumbsSpec() ext.Spec {
	return ext.Spec{
		Tag:         "breadcrumbs",
		Constructor: "Breadcrumbs",
		Props: []ext.Prop{
			{Name: "items", Type: ext.Strings},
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
		Models: []ext.Model{{Type: ext.ModelInt}},
		Events: []string{"choose"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *int
			if p, ok := n.ModelPtr().(*int); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0
				ptr = &tmp
			}
			items := n.Strings("items")
			components.Breadcrumbs(c, items, ptr)
		},
	}
}

// SidebarSpec 是 onevra 侧边栏容器。
func SidebarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "sidebar",
		Constructor: "Sidebar",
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
		Render: func(c *ui.Context, n *ext.Node) {
			el := components.Sidebar(c)
			n.Layout(el)
			if n.Children != nil {
				n.Children()
			}
		},
	}
}

// SidebarItemSpec 是 onevra 侧边栏项。
func SidebarItemSpec() ext.Spec {
	return ext.Spec{
		Tag:         "sidebar-item",
		Constructor: "SidebarItem",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "icon", Type: ext.String},
			{Name: "selected", Type: ext.Bool},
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
		Events: []string{"click"},
		Render: func(c *ui.Context, n *ext.Node) {
			var icon *ui.SVG
			if name := n.Str("icon"); name != "" {
				icon = n.SVG("", name)
			}
			el := components.SidebarItem(c, n.Str("label"), icon, n.Bool("selected"))
			n.Layout(el)
			if n.HasEvent("click") {
				el.OnClick(func() { n.Emit("click") })
			}
		},
	}
}

// SidebarSectionSpec 是 onevra 侧边栏分组。
func SidebarSectionSpec() ext.Spec {
	return ext.Spec{
		Tag:         "sidebar-section",
		Constructor: "SidebarSection",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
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
		Render: func(c *ui.Context, n *ext.Node) {
			el := components.SidebarSection(c, n.Str("label"), func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}
