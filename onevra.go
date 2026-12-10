// Package onevra 是 mygo-dsl 的 onevra 扩展库：
// 导入即声明 "onevra" 命名空间并注册 onevra 组件（onevra: 标签）与主题。
//
//	import _ "github.com/xuejike/mygo-dsl-onevra"
//
// 需要保持旧版无前缀 button/switch/tabs/number-input 的 onevra 外观时，
// 额外导入 compat 子包。
package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/theme"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

func init() {
	if err := ext.ClaimNamespace("onevra"); err != nil {
		panic("mygo-dsl-onevra: " + err.Error())
	}
	for _, s := range Specs() {
		if err := ext.Define("onevra", s); err != nil {
			panic("mygo-dsl-onevra: " + err.Error())
		}
	}
	if err := dsl.RegisterTheme("onevra", theme.Apply); err != nil {
		panic("mygo-dsl-onevra: " + err.Error())
	}
}

// Specs 返回本库的组件声明（标签不含命名空间前缀）。
// compat 子包用它们覆盖核心无前缀标签。
func Specs() []ext.Spec {
	return []ext.Spec{
		ButtonSpec(),
		SwitchSpec(),
		TabsSpec(),
		NumberInputSpec(),
		// 4.1 操作与导航
		IconButtonSpec(),
		ToggleButtonSpec(),
		HoldToConfirmSpec(),
		MenuSpec(),
		ContextMenuSpec(),
		BreadcrumbsSpec(),
		SidebarSpec(),
		SidebarItemSpec(),
		SidebarSectionSpec(),
		// 4.2 文本输入
		TextBoxSpec(),
		TagInputSpec(),
		TextSpec(),
		RichTextSpec(),
		// 4.3 选择与数值
		CheckboxSpec(),
		RadioSpec(),
		SelectSpec(),
		SliderSpec(),
		RatingSpec(),
		CalendarSpec(),
		CalendarPickerSpec(),
		TimePickerSpec(),
		ColorPickerSpec(),
		ColorViewSpec(),
		// 4.4 反馈与浮层
		BadgeSpec(),
		DialogSpec(),
		AlertDialogSpec(),
		PopoverSpec(),
		TooltipSpec(),
		ToastsSpec(),
		ProgressSpec(),
		ProgressRingSpec(),
		SkeletonSpec(),
		SpinnerSpec(),
		StepperSpec(),
		// 4.5 布局
		AccordionSpec(),
		CollapsibleSpec(),
		SplitSpec(),
		ScrollViewSpec(),
		ScrollEdgeBarSpec(),
		// 4.6 内容
		AvatarSpec(),
		ImageSpec(),
		ImageCompareSpec(),
		FileIconSpec(),
		ListSpec(),
		GridViewSpec(),
		TreeSpec(),
		TreeItemSpec(),
		TableSpec(),
		TableVirtualizedSpec(),
		// 第二批：设置与展示
		SettingsSpec(),
		HoneycombSpec(),
		CardStackSpec(),
		CarouselSpec(),
		FloatingButtonGroupSpec(),
		AvatarGroupSpec(),
		PixelGridSpec(),
		// 第二批：数据可视化
		ChartSpec(),
		RelationGraphSpec(),
		TreeGraphSpec(),
		FlowGraphSpec(),
		// 第二批：交互与背景
		CommandPaletteSpec(),
		ConversationSpec(),
		GestureSpec(),
		ShaderBackgroundSpec(),
		// 补全组件
		IconSpec(),
		NativeSelectSpec(),
		TreeVirtualizedSpec(),
	}
}

// ButtonSpec 是 onevra 按钮（variant: primary/outline/secondary/ghost）。
func ButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "button",
		Constructor: "Button",
		Props: []ext.Prop{
			{Name: "variant", Type: ext.String},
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
		Events:    []string{"click"},
		Container: true,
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
			el := n.Layout(components.Button(c, n.Text, variant))
			if n.Has("label") {
				el.Label(n.Str("label"))
			}
			if n.HasEvent("click") {
				el.OnClick(func() { n.Emit("click") })
			}
		},
	}
}

// SwitchSpec 是 onevra 开关（label / hide-label）。
func SwitchSpec() ext.Spec {
	return ext.Spec{
		Tag:         "switch",
		Constructor: "Switch",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "hide-label", Type: ext.Bool},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			// 未绑定 v-model 时用帧内临时值，避免上游 Switch 对 nil 解引用
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			var opts []components.SwitchOptions
			if n.Bool("hide-label") {
				opts = append(opts, components.SwitchOptions{HideLabel: true})
			}
			components.Switch(c, ptr, n.Str("label"), opts...)
		},
	}
}

// TabsSpec 是 onevra 标签页（variant: underline/segmented；labels 属性或 <tab> 子节点）。
func TabsSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tabs",
		Constructor: "Tabs",
		Props: []ext.Prop{
			{Name: "labels", Type: ext.Strings},
			{Name: "variant", Type: ext.String},
			{Name: "segmented", Type: ext.Bool},
			{Name: "underline", Type: ext.Bool},
		},
		Models:    []ext.Model{{Type: ext.ModelInt}},
		Slots:     []string{"tab"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			// 上游 Tabs 解引用 selected，未绑定 v-model 时用帧内临时值
			selected := intPtr(n)
			// 标签：优先 labels 属性，否则取 <tab> 子节点文本
			labels := n.Strings("labels")
			if len(labels) == 0 {
				for _, ch := range n.SlotChildren("tab") {
					labels = append(labels, ch.Text)
				}
			}
			variant := components.TabsUnderline
			if n.Bool("segmented") {
				variant = components.TabsSegmented
			}
			switch n.Str("variant") {
			case "segmented":
				variant = components.TabsSegmented
			case "underline":
				variant = components.TabsUnderline
			}
			components.Tabs(c, selected, variant, labels...)
		},
	}
}

// NumberInputSpec 是 onevra 数值输入（min/max/step/width）。
func NumberInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "number-input",
		Constructor: "NumberInput",
		Props: []ext.Prop{
			{Name: "min", Type: ext.Float},
			{Name: "max", Type: ext.Float},
			{Name: "step", Type: ext.Float},
			{Name: "width", Type: ext.Float},
			{Name: "padding", Type: ext.FloatList},
			{Name: "gap", Type: ext.Float},
			{Name: "grow", Type: ext.Float},
			{Name: "fill", Type: ext.Bool},
			{Name: "height", Type: ext.Float},
			{Name: "radius", Type: ext.Float},
			{Name: "background", Type: ext.Color},
			{Name: "border", Type: ext.Color},
			{Name: "tooltip", Type: ext.String},
			{Name: "disabled", Type: ext.Bool},
			{Name: "hidden", Type: ext.Bool},
		},
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *float64
			if p, ok := n.ModelPtr().(*float64); ok {
				ptr = p
			}
			lo, hi, step := 0.0, 100.0, 1.0
			if v := n.Float("min"); v != 0 {
				lo = v
			}
			if v := n.Float("max"); v != 0 {
				hi = v
			}
			if v := n.Float("step"); v > 0 {
				step = v
			}
			// 确保 ptr 不为 nil 且值有效
			if ptr == nil {
				tmp := 0.0
				ptr = &tmp
			}
			if *ptr < lo || *ptr > hi {
				*ptr = lo
			}
			el := components.NumberInput(c, ptr, lo, hi, step)
			if v := n.Float("width"); v > 0 {
				el.Width(float32(v))
			}
		},
	}
}
