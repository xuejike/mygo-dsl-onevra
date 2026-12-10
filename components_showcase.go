package onevra

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// HoneycombSpec 是 onevra 蜂窝布局（<item> 子节点声明单元格）。
// v-model（string）绑定选中项 ID；@choose 在用户选择时携带 ID 触发。
// 需放在有界高度的父容器中。
func HoneycombSpec() ext.Spec {
	return ext.Spec{
		Tag:         "honeycomb",
		Constructor: "Honeycomb",
		Props: []ext.Prop{
			{Name: "curvature", Type: ext.Float},
			{Name: "gap", Type: ext.Float},
			{Name: "offset-y", Type: ext.Float},
			{Name: "selected-label", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"choose", "press"},
		Slots:  []string{"item"},
		Render: func(c *ui.Context, n *ext.Node) {
			children := n.SlotChildren("item")
			if len(children) == 0 {
				return
			}
			items := make([]components.HoneycombItem, 0, len(children))
			for i, ch := range children {
				id := childID(ch, "item", i)
				label := childStrOr(ch, "label", id)
				item := components.HoneycombItem{
					ID:      id,
					Label:   label,
					Caption: childStr(ch, "caption"),
					Ring:    childColor(ch, "ring"),
				}
				if ch.HasChildren && ch.Render != nil {
					render := ch.Render
					item.Content = func(cc *ui.Context, size float32) { render() }
				} else {
					// 无子内容时画默认圆形单元，保证可见
					item.Content = func(cc *ui.Context, size float32) {
						t := cc.Theme()
						ui.Box(cc).Size(size, size).Radius(size/2).
							Background(t.Surface).Border(1, t.Border).Center().Children(func() {
							components.Text(cc, label).FontSize(size * 0.3).SingleLine()
						})
					}
				}
				items = append(items, item)
			}
			selected := ""
			if ptr, ok := n.ModelPtr().(*string); ok && ptr != nil {
				selected = *ptr
			}
			// Selected 匹配不到任何项时 Honeycomb 不渲染，回退到第一项
			matched := false
			for _, it := range items {
				if it.ID == selected {
					matched = true
					break
				}
			}
			if !matched {
				selected = items[0].ID
			}
			opts := components.HoneycombOptions{
				Items:         items,
				Selected:      selected,
				SelectedLabel: n.Str("selected-label"),
				Curvature:     float32(n.Float("curvature")),
				Gap:           float32(n.Float("gap")),
				OffsetY:       float32(n.Float("offset-y")),
			}
			if n.HasEvent("press") {
				opts.OnPress = func() { n.Emit("press") }
			}
			if chosen := components.Honeycomb(c, opts); chosen != "" {
				if ptr, ok := n.ModelPtr().(*string); ok && ptr != nil {
					*ptr = chosen
				}
				n.Emit("choose", chosen)
			}
		},
	}
}

// CardStackSpec 是 onevra 卡片堆叠（<card> 子节点声明卡片）。
// @decide 携带 (id, "left"/"right")，@undo 携带 id，@reset 全部撤回时触发。
func CardStackSpec() ext.Spec {
	return ext.Spec{
		Tag:         "card-stack",
		Constructor: "CardStack",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "left-label", Type: ext.String},
			{Name: "right-label", Type: ext.String},
			{Name: "left-outcome", Type: ext.String},
			{Name: "right-outcome", Type: ext.String},
		},
		Events: []string{"decide", "undo", "reset"},
		Slots:  []string{"card"},
		Render: func(c *ui.Context, n *ext.Node) {
			children := n.SlotChildren("card")
			items := make([]components.CardStackItem, 0, len(children))
			for i, ch := range children {
				id := childID(ch, "card", i)
				label := childStrOr(ch, "label", id)
				item := components.CardStackItem{ID: id, Label: label}
				if ch.HasChildren && ch.Render != nil {
					render := ch.Render
					item.Content = func(cc *ui.Context, radius float32) { render() }
				} else {
					// 无子内容时画默认卡面
					item.Content = func(cc *ui.Context, radius float32) {
						t := cc.Theme()
						ui.Box(cc).Fill().Radius(radius).Background(t.Surface).
							Border(1, t.Border).Padding(16).Center().Children(func() {
							components.Text(cc, label).Bold()
						})
					}
				}
				items = append(items, item)
			}
			root := ui.Box(c)
			state := ui.Local(root, "onevra.dsl.card-stack", func() components.CardStackState {
				return components.CardStackState{}
			})
			opts := components.CardStackOptions{
				Items:        items,
				Label:        n.Str("label"),
				LeftLabel:    n.Str("left-label"),
				RightLabel:   n.Str("right-label"),
				LeftOutcome:  n.Str("left-outcome"),
				RightOutcome: n.Str("right-outcome"),
			}
			root.Children(func() {
				ev := components.CardStack(c, state, opts)
				switch ev.Action {
				case components.CardStackDecided:
					decision := "left"
					if ev.Decision == components.CardRight {
						decision = "right"
					}
					n.Emit("decide", ev.ID, decision)
				case components.CardStackUndone:
					n.Emit("undo", ev.ID)
				case components.CardStackReset:
					n.Emit("reset")
				}
			})
		},
	}
}

// CarouselSpec 是 onevra 轮播（<slide> 子节点声明幻灯片）。
// v-model（int）双向绑定当前页；interval 为秒，>0 时显示播放控件。
func CarouselSpec() ext.Spec {
	return ext.Spec{
		Tag:         "carousel",
		Constructor: "Carousel",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "slide-width", Type: ext.Float},
			{Name: "interval", Type: ext.Float},
		},
		Models: []ext.Model{{Type: ext.ModelInt}},
		Events: []string{"change"},
		Slots:  []string{"slide"},
		Render: func(c *ui.Context, n *ext.Node) {
			children := n.SlotChildren("slide")
			root := ui.Box(c).FillWidth().MinWidth(0)
			state := ui.Local(root, "onevra.dsl.carousel", func() components.CarouselState {
				return components.CarouselState{}
			})
			idxPtr, _ := n.ModelPtr().(*int)
			if idxPtr != nil && *idxPtr != state.Index {
				state.Index = *idxPtr
			}
			opts := components.CarouselOptions{
				Label:      n.Str("label"),
				Count:      len(children),
				SlideWidth: float32(n.Float("slide-width")),
				Slide: func(cc *ui.Context, i int) {
					if i >= 0 && i < len(children) && children[i].Render != nil {
						children[i].Render()
					}
				},
			}
			if iv := n.Float("interval"); iv > 0 {
				opts.Interval = time.Duration(iv * float64(time.Second))
			}
			root.Children(func() {
				el := components.Carousel(c, state, opts)
				// 回写 v-model 并派发 change
				if idxPtr != nil {
					*idxPtr = state.Index
				}
				if el.Changed() {
					n.Emit("change", state.Index)
				}
			})
		},
	}
}

// FloatingButtonGroupSpec 是 onevra 浮动按钮组
// （<button>/<separator> 子节点，按声明顺序排列）。
// @click 携带被激活按钮的 ID。
func FloatingButtonGroupSpec() ext.Spec {
	return ext.Spec{
		Tag:         "floating-button-group",
		Constructor: "FloatingButtonGroup",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "variant", Type: ext.String},
			{Name: "orientation", Type: ext.String},
		},
		Events: []string{"click"},
		Slots:  []string{"button", "separator"},
		Render: func(c *ui.Context, n *ext.Node) {
			var items []components.FloatingButtonGroupItem
			for i, ch := range n.OrderedChildren {
				switch ch.Tag {
				case "separator":
					items = append(items, components.FloatingButtonGroupItem{Separator: true})
				case "button":
					id := childID(ch, "button", i)
					label := childStrOr(ch, "label", strings.TrimSpace(ch.Text))
					if label == "" {
						label = id
					}
					item := components.FloatingButtonGroupItem{
						ID:       id,
						Label:    label,
						IconOnly: childBool(ch, "icon-only"),
						Disabled: childBool(ch, "disabled"),
						Toggle:   childBool(ch, "toggle"),
						On:       childBool(ch, "on"),
						Shortcut: childStr(ch, "shortcut"),
					}
					if name := childStr(ch, "icon"); name != "" {
						if svg := n.SVG("", name); svg != nil {
							item.Icon = func() *ui.SVG { return svg }
						}
					}
					items = append(items, item)
				}
			}
			variant := components.FloatingButtonGroupMuted
			if n.Str("variant") == "raised" {
				variant = components.FloatingButtonGroupRaised
			}
			orientation := ui.Horizontal
			if n.Str("orientation") == "vertical" {
				orientation = ui.Vertical
			}
			g := components.FloatingButtonGroup(c, n.Str("label"), variant, orientation, items)
			if id := g.Clicked(); id != "" {
				n.Emit("click", id)
			}
		},
	}
}

// AvatarGroupSpec 是 onevra 头像组（<member> 子节点声明成员）。
func AvatarGroupSpec() ext.Spec {
	return ext.Spec{
		Tag:         "avatar-group",
		Constructor: "AvatarGroup",
		Props: []ext.Prop{
			{Name: "max", Type: ext.Int},
			{Name: "size", Type: ext.Float},
			{Name: "overlap", Type: ext.Float},
			{Name: "reverse", Type: ext.Bool},
			{Name: "label", Type: ext.String},
		},
		Slots: []string{"member"},
		Render: func(c *ui.Context, n *ext.Node) {
			children := n.SlotChildren("member")
			members := make([]components.AvatarGroupMember, 0, len(children))
			for _, ch := range children {
				name := childStrOr(ch, "name", strings.TrimSpace(ch.Text))
				m := components.AvatarGroupMember{Name: name}
				switch childStr(ch, "status") {
				case "online":
					m.Status = components.AvatarOnline
				case "offline":
					m.Status = components.AvatarOffline
				}
				members = append(members, m)
			}
			opts := components.AvatarGroupOptions{
				Max:     n.Int("max"),
				Size:    float32(n.Float("size")),
				Overlap: float32(n.Float("overlap")),
				Reverse: n.Bool("reverse"),
				Label:   n.Str("label"),
			}
			components.AvatarGroup(c, members, opts)
		},
	}
}

// PixelGridSpec 是 onevra 像素网格背景容器（子节点渲染在网格之上）。
func PixelGridSpec() ext.Spec {
	return ext.Spec{
		Tag:         "pixel-grid",
		Constructor: "PixelGrid",
		Props: []ext.Prop{
			{Name: "spacing", Type: ext.Float},
			{Name: "major-every", Type: ext.Int},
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
			opts := components.PixelGridOptions{
				Spacing:    float32(n.Float("spacing")),
				MajorEvery: n.Int("major-every"),
			}
			el := n.Layout(components.PixelGrid(c, opts))
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}
