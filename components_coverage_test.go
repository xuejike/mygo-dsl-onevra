package onevra

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestAllComponentsRegistered 验证所有组件已注册到 onevra 命名空间。
func TestAllComponentsRegistered(t *testing.T) {
	tags := []string{
		// 基础组件
		"button", "switch", "tabs", "number-input",
		// 操作与导航
		"icon-button", "toggle-button", "hold-to-confirm",
		"menu", "context-menu", "breadcrumbs",
		"sidebar", "sidebar-item", "sidebar-section",
		// 文本输入
		"text-box", "tag-input", "text", "rich-text",
		// 选择与数值
		"checkbox", "radio", "select", "native-select",
		"slider", "rating",
		"calendar", "calendar-picker", "time-picker",
		"color-picker", "color-view",
		// 反馈与浮层
		"badge", "dialog", "alert-dialog",
		"popover", "tooltip", "toasts",
		"progress", "progress-ring",
		"skeleton", "spinner", "stepper",
		// 布局
		"accordion", "collapsible", "split",
		"scroll-view", "scroll-edge-bar",
		// 内容
		"avatar", "image", "image-compare",
		"file-icon", "icon",
		"list", "grid-view",
		"tree", "tree-item", "tree-virtualized",
		"table", "table-virtualized",
		// 进阶组件
		"settings",
		"honeycomb", "card-stack", "carousel",
		"floating-button-group", "avatar-group", "pixel-grid",
		"chart", "relation-graph", "tree-graph", "flow-graph",
		"command-palette", "conversation", "gesture", "shader-background",
	}
	for _, tag := range tags {
		if spec := ext.Lookup("onevra", tag); spec == nil {
			t.Errorf("onevra:%s 未注册", tag)
		}
	}
}

// TestComponentCount 验证组件总数。
func TestComponentCount(t *testing.T) {
	specs := Specs()
	// 71 个组件（含子包组件和辅助组件）
	expected := 71
	if len(specs) != expected {
		t.Errorf("组件数量应为 %d，实际 %d", expected, len(specs))
	}
}

// TestComponentTagUniqueness 验证所有标签唯一。
func TestComponentTagUniqueness(t *testing.T) {
	specs := Specs()
	seen := make(map[string]bool)
	for _, s := range specs {
		if seen[s.Tag] {
			t.Errorf("标签 %q 重复", s.Tag)
		}
		seen[s.Tag] = true
	}
}

// TestNewComponentsSmoke 测试新增组件的冒烟测试。
func TestNewComponentsSmoke(t *testing.T) {
	t.Run("icon", func(t *testing.T) {
		spec := IconSpec()
		node := &ext.Node{
			Tag:   "onevra:icon",
			Props: map[string]any{"name": "lucide.Search", "size": 24.0, "label": "搜索"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			spec.Render(c, node)
		}, 100, 100)
		tt.Frame()
	})

	t.Run("native-select", func(t *testing.T) {
		spec := NativeSelectSpec()
		sel := "中"
		node := &ext.Node{
			Tag:    "onevra:native-select",
			Props:  map[string]any{"options": []string{"低", "中", "高"}},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelString, Ptr: &sel}},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			spec.Render(c, node)
		}, 200, 40)
		tt.Frame()
	})

	t.Run("native-select 无 v-model", func(t *testing.T) {
		spec := NativeSelectSpec()
		node := &ext.Node{
			Tag:   "onevra:native-select",
			Props: map[string]any{"options": []string{"低", "中", "高"}},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			spec.Render(c, node)
		}, 200, 40)
		tt.Frame()
	})

	t.Run("tree-virtualized", func(t *testing.T) {
		spec := TreeVirtualizedSpec()
		node := &ext.Node{
			Tag:   "onevra:tree-virtualized",
			Props: map[string]any{"height": 200.0},
			Slots: map[string][]*ext.Child{
				"node": {
					child("node", map[string]any{"label": "根节点"}, "root"),
					child("node", map[string]any{"label": "子节点", "parent": "root"}, "child"),
				},
			},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			spec.Render(c, node)
		}, 300, 200)
		tt.Frame()
	})

	t.Run("tree-virtualized 空节点", func(t *testing.T) {
		spec := TreeVirtualizedSpec()
		node := &ext.Node{
			Tag:   "onevra:tree-virtualized",
			Props: map[string]any{},
			Slots: map[string][]*ext.Child{},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			spec.Render(c, node)
		}, 300, 200)
		tt.Frame()
	})
}

// TestComponentMappingCorrectness 验证组件映射关系正确。
func TestComponentMappingCorrectness(t *testing.T) {
	cases := []struct {
		name      string
		spec      ext.Spec
		node      *ext.Node
		expectTag string
	}{
		{
			name:      "button → components.Button",
			spec:      ButtonSpec(),
			node:      &ext.Node{Tag: "onevra:button", Props: map[string]any{"label": "按钮", "variant": "primary"}},
			expectTag: "button",
		},
		{
			name:      "switch → components.Switch",
			spec:      SwitchSpec(),
			node:      &ext.Node{Tag: "onevra:switch", Props: map[string]any{"label": "开关"}},
			expectTag: "switch",
		},
		{
			name:      "checkbox → components.Checkbox",
			spec:      CheckboxSpec(),
			node:      &ext.Node{Tag: "onevra:checkbox", Props: map[string]any{"label": "选项"}},
			expectTag: "checkbox",
		},
		{
			name:      "radio → components.Radio",
			spec:      RadioSpec(),
			node:      &ext.Node{Tag: "onevra:radio", Props: map[string]any{"value": "a", "label": "甲"}},
			expectTag: "radio",
		},
		{
			name:      "slider → components.Slider",
			spec:      SliderSpec(),
			node:      &ext.Node{Tag: "onevra:slider", Props: map[string]any{"min": 0.0, "max": 100.0}},
			expectTag: "slider",
		},
		{
			name:      "rating → components.Rating",
			spec:      RatingSpec(),
			node:      &ext.Node{Tag: "onevra:rating", Props: map[string]any{"max": 5}},
			expectTag: "rating",
		},
		{
			name:      "progress → components.Progress",
			spec:      ProgressSpec(),
			node:      &ext.Node{Tag: "onevra:progress", Props: map[string]any{"value": 50.0}},
			expectTag: "progress",
		},
		{
			name:      "progress-ring → components.ProgressRing",
			spec:      ProgressRingSpec(),
			node:      &ext.Node{Tag: "onevra:progress-ring", Props: map[string]any{"value": 75.0}},
			expectTag: "progress-ring",
		},
		{
			name:      "spinner → components.Spinner",
			spec:      SpinnerSpec(),
			node:      &ext.Node{Tag: "onevra:spinner", Props: map[string]any{"variant": "ring"}},
			expectTag: "spinner",
		},
		{
			name:      "avatar → components.Avatar",
			spec:      AvatarSpec(),
			node:      &ext.Node{Tag: "onevra:avatar", Props: map[string]any{"name": "张三", "size": 36.0}},
			expectTag: "avatar",
		},
		{
			name:      "badge → components.Badge",
			spec:      BadgeSpec(),
			node:      &ext.Node{Tag: "onevra:badge", Props: map[string]any{"text": "新", "variant": "accent"}},
			expectTag: "badge",
		},
		{
			name:      "text → components.Text",
			spec:      TextSpec(),
			node:      &ext.Node{Tag: "onevra:text", Props: map[string]any{}, Text: "测试文本"},
			expectTag: "text",
		},
		{
			name:      "icon → components.Icon",
			spec:      IconSpec(),
			node:      &ext.Node{Tag: "onevra:icon", Props: map[string]any{"name": "lucide.Search", "size": 24.0}},
			expectTag: "icon",
		},
		{
			name:      "native-select → components.NativeSelect",
			spec:      NativeSelectSpec(),
			node:      &ext.Node{Tag: "onevra:native-select", Props: map[string]any{"options": []string{"低", "中", "高"}}},
			expectTag: "native-select",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.spec.Tag != tc.expectTag {
				t.Errorf("Spec.Tag = %q，期望 %q", tc.spec.Tag, tc.expectTag)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				tc.spec.Render(c, tc.node)
			}, 300, 200)
			tt.Frame()
		})
	}
}

// TestComponentVModelTypes 验证 v-model 类型映射正确。
func TestComponentVModelTypes(t *testing.T) {
	cases := []struct {
		name       string
		spec       ext.Spec
		modelType  ext.ModelType
		expectType ext.ModelType
	}{
		{"checkbox → bool", CheckboxSpec(), ext.ModelBool, ext.ModelBool},
		{"switch → bool", SwitchSpec(), ext.ModelBool, ext.ModelBool},
		{"radio → string", RadioSpec(), ext.ModelString, ext.ModelString},
		{"select → string", SelectSpec(), ext.ModelString, ext.ModelString},
		{"native-select → string", NativeSelectSpec(), ext.ModelString, ext.ModelString},
		{"slider → float", SliderSpec(), ext.ModelFloat, ext.ModelFloat},
		{"rating → int", RatingSpec(), ext.ModelInt, ext.ModelInt},
		{"calendar → time", CalendarSpec(), ext.ModelTime, ext.ModelTime},
		{"calendar-picker → time", CalendarPickerSpec(), ext.ModelTime, ext.ModelTime},
		{"time-picker → time", TimePickerSpec(), ext.ModelTime, ext.ModelTime},
		{"color-picker → color", ColorPickerSpec(), ext.ModelColor, ext.ModelColor},
		{"color-view → color", ColorViewSpec(), ext.ModelColor, ext.ModelColor},
		{"tabs → int", TabsSpec(), ext.ModelInt, ext.ModelInt},
		{"number-input → float", NumberInputSpec(), ext.ModelFloat, ext.ModelFloat},
		{"dialog → bool", DialogSpec(), ext.ModelBool, ext.ModelBool},
		{"alert-dialog → bool", AlertDialogSpec(), ext.ModelBool, ext.ModelBool},
		{"split → float", SplitSpec(), ext.ModelFloat, ext.ModelFloat},
		{"image-compare → float", ImageCompareSpec(), ext.ModelFloat, ext.ModelFloat},
		{"tree-item → bool", TreeItemSpec(), ext.ModelBool, ext.ModelBool},
		{"collapsible → bool", CollapsibleSpec(), ext.ModelBool, ext.ModelBool},
		{"carousel → int", CarouselSpec(), ext.ModelInt, ext.ModelInt},
		{"honeycomb → string", HoneycombSpec(), ext.ModelString, ext.ModelString},
		{"flow-graph → string", FlowGraphSpec(), ext.ModelString, ext.ModelString},
		{"command-palette → bool", CommandPaletteSpec(), ext.ModelBool, ext.ModelBool},
		{"settings → string", SettingsSpec(), ext.ModelString, ext.ModelString},
		{"tag-input → strings", TagInputSpec(), ext.ModelStrings, ext.ModelStrings},
		{"text-box → string", TextBoxSpec(), ext.ModelString, ext.ModelString},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.spec.Models) == 0 {
				t.Fatal("组件应声明 v-model")
			}
			if tc.spec.Models[0].Type != tc.expectType {
				t.Errorf("v-model 类型 = %v，期望 %v", tc.spec.Models[0].Type, tc.expectType)
			}
		})
	}
}

// TestComponentSlots 验证槽子节点定义正确。
func TestComponentSlots(t *testing.T) {
	cases := []struct {
		name        string
		spec        ext.Spec
		expectSlots []string
	}{
		{"split", SplitSpec(), []string{"first", "second"}},
		{"image-compare", ImageCompareSpec(), []string{"before", "after"}},
		{"popover", PopoverSpec(), []string{"anchor"}},
		{"tooltip", TooltipSpec(), []string{"anchor"}},
		{"accordion", AccordionSpec(), []string{"accordion-item"}},
		{"settings", SettingsSpec(), []string{"item"}},
		{"honeycomb", HoneycombSpec(), []string{"item"}},
		{"card-stack", CardStackSpec(), []string{"card"}},
		{"carousel", CarouselSpec(), []string{"slide"}},
		{"floating-button-group", FloatingButtonGroupSpec(), []string{"button", "separator"}},
		{"avatar-group", AvatarGroupSpec(), []string{"member"}},
		{"chart", ChartSpec(), []string{"series", "slice"}},
		{"relation-graph", RelationGraphSpec(), []string{"node", "edge"}},
		{"tree-graph", TreeGraphSpec(), []string{"node"}},
		{"flow-graph", FlowGraphSpec(), []string{"node", "edge"}},
		{"command-palette", CommandPaletteSpec(), []string{"item"}},
		{"tree-virtualized", TreeVirtualizedSpec(), []string{"node"}},
		{"menu", MenuSpec(), []string{"menu-item", "menu-separator"}},
		{"context-menu", ContextMenuSpec(), []string{"anchor", "menu-item", "menu-separator"}},
		{"tabs", TabsSpec(), []string{"tab"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.spec.Slots) != len(tc.expectSlots) {
				t.Errorf("槽数量 = %d，期望 %d", len(tc.spec.Slots), len(tc.expectSlots))
				return
			}
			for i, s := range tc.spec.Slots {
				if s != tc.expectSlots[i] {
					t.Errorf("槽[%d] = %q，期望 %q", i, s, tc.expectSlots[i])
				}
			}
		})
	}
}

// TestComponentEvents 验证事件定义正确。
func TestComponentEvents(t *testing.T) {
	cases := []struct {
		name         string
		spec         ext.Spec
		expectEvents []string
	}{
		{"button", ButtonSpec(), []string{"click"}},
		{"icon-button", IconButtonSpec(), []string{"click"}},
		{"toggle-button", ToggleButtonSpec(), []string{"change"}},
		{"hold-to-confirm", HoldToConfirmSpec(), []string{"confirm"}},
		{"menu", MenuSpec(), []string{"select"}},
		{"context-menu", ContextMenuSpec(), []string{"select"}},
		{"breadcrumbs", BreadcrumbsSpec(), []string{"choose"}},
		{"sidebar-item", SidebarItemSpec(), []string{"click"}},
		{"text-box", TextBoxSpec(), []string{"change", "submit"}},
		{"tag-input", TagInputSpec(), []string{"change"}},
		{"alert-dialog", AlertDialogSpec(), []string{"confirm", "cancel"}},
		{"honeycomb", HoneycombSpec(), []string{"choose", "press"}},
		{"card-stack", CardStackSpec(), []string{"decide", "undo", "reset"}},
		{"carousel", CarouselSpec(), []string{"change"}},
		{"floating-button-group", FloatingButtonGroupSpec(), []string{"click"}},
		{"relation-graph", RelationGraphSpec(), []string{"open"}},
		{"tree-graph", TreeGraphSpec(), []string{"open"}},
		{"flow-graph", FlowGraphSpec(), []string{"select", "open"}},
		{"command-palette", CommandPaletteSpec(), []string{"activate"}},
		{"gesture", GestureSpec(), []string{"pan", "zoom"}},
		{"settings", SettingsSpec(), []string{"close"}},
		{"number-input", NumberInputSpec(), []string{"change", "submit"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.spec.Events) != len(tc.expectEvents) {
				t.Errorf("事件数量 = %d，期望 %d: %v", len(tc.spec.Events), len(tc.expectEvents), tc.spec.Events)
				return
			}
			for i, e := range tc.spec.Events {
				if e != tc.expectEvents[i] {
					t.Errorf("事件[%d] = %q，期望 %q", i, e, tc.expectEvents[i])
				}
			}
		})
	}
}
