package onevra

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestBatch2Registered 验证第二批组件全部注册到 onevra 命名空间。
func TestBatch2Registered(t *testing.T) {
	tags := []string{
		"settings", "honeycomb", "card-stack", "carousel",
		"floating-button-group", "avatar-group", "pixel-grid",
		"chart", "relation-graph", "tree-graph", "flow-graph",
		"command-palette", "conversation", "gesture", "shader-background",
	}
	for _, tag := range tags {
		if ext.Lookup("onevra", tag) == nil {
			t.Errorf("onevra:%s 未注册", tag)
		}
	}
}

// renderSpec 在测试器中渲染一个 Spec，返回捕获到的事件。
func renderSpec(t *testing.T, spec ext.Spec, node *ext.Node, w, h int) [][]any {
	t.Helper()
	var events [][]any
	node.Emit = func(event string, args ...any) {
		events = append(events, append([]any{event}, args...))
	}
	tt := ui.NewTester(func(c *ui.Context) {
		spec.Render(c, node)
	}, w, h)
	tt.Frame()
	return events
}

// child 构造一个槽子节点。
func child(tag string, props map[string]any, text string) *ext.Child {
	if props == nil {
		props = map[string]any{}
	}
	return &ext.Child{Tag: tag, Props: props, Text: text}
}

func TestBatch2Smoke(t *testing.T) {
	t.Run("settings", func(t *testing.T) {
		spec := SettingsSpec()
		cat := ""
		node := &ext.Node{
			Tag:    "onevra:settings",
			Props:  map[string]any{"title": "设置"},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelString, Ptr: &cat}},
			Slots: map[string][]*ext.Child{"item": {
				child("item", map[string]any{
					"category": "general", "category-title": "通用",
					"group": "startup", "group-title": "启动",
					"title": "开机自启", "description": "登录时启动",
				}, ""),
				child("item", map[string]any{
					"category": "sound", "category-title": "声音", "title": "音量",
				}, ""),
			}},
		}
		renderSpec(t, spec, node, 600, 400)
		if cat != "general" {
			t.Errorf("v-model 应回写首个分类，得到 %q", cat)
		}
	})

	t.Run("honeycomb", func(t *testing.T) {
		spec := HoneycombSpec()
		sel := "b"
		node := &ext.Node{
			Tag:    "onevra:honeycomb",
			Props:  map[string]any{},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelString, Ptr: &sel}},
			Slots: map[string][]*ext.Child{"item": {
				child("item", map[string]any{"label": "A"}, "a"),
				child("item", map[string]any{"label": "B", "caption": "乙"}, "b"),
			}},
		}
		renderSpec(t, spec, node, 400, 300)
	})

	t.Run("honeycomb 选中项缺失时回退", func(t *testing.T) {
		spec := HoneycombSpec()
		sel := "missing"
		node := &ext.Node{
			Tag:    "onevra:honeycomb",
			Props:  map[string]any{},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelString, Ptr: &sel}},
			Slots: map[string][]*ext.Child{"item": {
				child("item", nil, "a"),
			}},
		}
		renderSpec(t, spec, node, 400, 300)
	})

	t.Run("card-stack", func(t *testing.T) {
		spec := CardStackSpec()
		node := &ext.Node{
			Tag:   "onevra:card-stack",
			Props: map[string]any{"left-label": "跳过", "right-label": "保留"},
			Slots: map[string][]*ext.Child{"card": {
				child("card", map[string]any{"label": "里斯本"}, "lisbon"),
				child("card", nil, "porto"),
			}},
		}
		renderSpec(t, spec, node, 400, 480)
	})

	t.Run("carousel", func(t *testing.T) {
		spec := CarouselSpec()
		idx := 1
		node := &ext.Node{
			Tag:    "onevra:carousel",
			Props:  map[string]any{"interval": 3.0},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelInt, Ptr: &idx}},
			Slots: map[string][]*ext.Child{"slide": {
				child("slide", nil, "一"),
				child("slide", nil, "二"),
				child("slide", nil, "三"),
			}},
		}
		renderSpec(t, spec, node, 500, 240)
		if idx != 1 {
			t.Errorf("v-model 应保持索引 1，得到 %d", idx)
		}
	})

	t.Run("floating-button-group", func(t *testing.T) {
		spec := FloatingButtonGroupSpec()
		node := &ext.Node{
			Tag:   "onevra:floating-button-group",
			Props: map[string]any{"label": "工具栏", "variant": "raised"},
			Slots: map[string][]*ext.Child{
				"button": {
					child("button", map[string]any{"label": "复制", "shortcut": "⌘C"}, "copy"),
					child("button", map[string]any{"label": "粘贴", "toggle": true, "on": true}, "paste"),
				},
				"separator": {child("separator", nil, "")},
			},
			OrderedChildren: []*ext.Child{
				child("button", map[string]any{"label": "复制"}, "copy"),
				child("separator", nil, ""),
				child("button", map[string]any{"label": "粘贴"}, "paste"),
			},
		}
		renderSpec(t, spec, node, 300, 60)
	})

	t.Run("avatar-group", func(t *testing.T) {
		spec := AvatarGroupSpec()
		node := &ext.Node{
			Tag:   "onevra:avatar-group",
			Props: map[string]any{"max": 2, "size": 28.0},
			Slots: map[string][]*ext.Child{"member": {
				child("member", map[string]any{"status": "online"}, "张三"),
				child("member", nil, "李四"),
				child("member", map[string]any{"status": "offline"}, "王五"),
			}},
		}
		renderSpec(t, spec, node, 300, 60)
	})

	t.Run("pixel-grid", func(t *testing.T) {
		spec := PixelGridSpec()
		node := &ext.Node{
			Tag:      "onevra:pixel-grid",
			Props:    map[string]any{"spacing": 12.0, "major-every": 4, "width": 200.0, "height": 120.0},
			Children: func() {},
		}
		renderSpec(t, spec, node, 300, 200)
	})

	t.Run("chart 直角坐标", func(t *testing.T) {
		for _, kind := range []string{"bar", "line", "area", "stacked-bar"} {
			spec := ChartSpec()
			node := &ext.Node{
				Tag:   "onevra:chart",
				Props: map[string]any{"type": kind, "labels": []string{"一", "二", "三"}},
				Slots: map[string][]*ext.Child{"series": {
					child("series", map[string]any{"label": "收入", "values": []any{3.0, 5.0, 4.0}}, "s1"),
					child("series", map[string]any{"label": "支出", "values": "2 4 3", "color": "#718eac"}, "s2"),
				}},
			}
			renderSpec(t, spec, node, 400, 300)
		}
	})

	t.Run("chart 切片类", func(t *testing.T) {
		for _, kind := range []string{"donut", "bubble", "split-bar"} {
			spec := ChartSpec()
			node := &ext.Node{
				Tag:   "onevra:chart",
				Props: map[string]any{"type": kind},
				Slots: map[string][]*ext.Child{"slice": {
					child("slice", map[string]any{"label": "桌面", "value": "52"}, "desktop"),
					child("slice", map[string]any{"label": "移动", "value": 48.0}, "mobile"),
				}},
			}
			renderSpec(t, spec, node, 400, 300)
		}
	})

	t.Run("relation-graph", func(t *testing.T) {
		spec := RelationGraphSpec()
		node := &ext.Node{
			Tag:   "onevra:relation-graph",
			Props: map[string]any{"height": 200.0},
			Slots: map[string][]*ext.Child{
				"node": {
					child("node", map[string]any{"label": "甲", "group": "a"}, "n1"),
					child("node", map[string]any{"label": "乙", "group": "b"}, "n2"),
				},
				"edge": {
					child("edge", map[string]any{"source": "n1", "target": "n2"}, ""),
				},
			},
			Events: map[string]bool{"open": true},
		}
		renderSpec(t, spec, node, 400, 300)
	})

	t.Run("tree-graph", func(t *testing.T) {
		spec := TreeGraphSpec()
		node := &ext.Node{
			Tag:   "onevra:tree-graph",
			Props: map[string]any{"height": 200.0},
			Slots: map[string][]*ext.Child{"node": {
				child("node", map[string]any{"label": "根"}, "root"),
				child("node", map[string]any{"label": "叶一", "parent": "root", "value": "30"}, "leaf1"),
				child("node", map[string]any{"label": "叶二", "parent": "root", "value": 70.0}, "leaf2"),
				child("node", map[string]any{"label": "悬空", "parent": "nope", "value": 10.0}, "orphan"),
			}},
		}
		renderSpec(t, spec, node, 400, 300)
	})

	t.Run("flow-graph", func(t *testing.T) {
		spec := FlowGraphSpec()
		sel := ""
		node := &ext.Node{
			Tag:    "onevra:flow-graph",
			Props:  map[string]any{"direction": "ltr", "height": 220.0},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelString, Ptr: &sel}},
			Slots: map[string][]*ext.Child{
				"node": {
					child("node", map[string]any{"label": "开始", "description": "入口"}, "start"),
					child("node", map[string]any{"label": "结束", "muted": true}, "end"),
				},
				"edge": {
					child("edge", map[string]any{"source": "start", "target": "end", "label": "完成", "dashed": true}, ""),
				},
			},
			Events: map[string]bool{"select": true},
		}
		renderSpec(t, spec, node, 500, 300)
	})

	t.Run("command-palette 视图", func(t *testing.T) {
		spec := CommandPaletteSpec()
		node := &ext.Node{
			Tag:   "onevra:command-palette",
			Props: map[string]any{"placeholder": "搜索命令…"},
			Slots: map[string][]*ext.Child{"item": {
				child("item", map[string]any{"title": "新建文件", "group": "文件", "shortcut": "⌘N"}, "new"),
				child("item", map[string]any{"title": "保存", "disabled": true}, "save"),
			}},
			Events: map[string]bool{"activate": true},
		}
		renderSpec(t, spec, node, 480, 360)
	})

	t.Run("command-palette 对话框", func(t *testing.T) {
		spec := CommandPaletteSpec()
		open := true
		node := &ext.Node{
			Tag:    "onevra:command-palette",
			Props:  map[string]any{"dialog": true},
			Models: map[string]*ext.ModelBinding{"": {Type: ext.ModelBool, Ptr: &open}},
			Slots: map[string][]*ext.Child{"item": {
				child("item", map[string]any{"title": "命令一"}, "c1"),
			}},
		}
		renderSpec(t, spec, node, 480, 360)
	})

	t.Run("conversation", func(t *testing.T) {
		spec := ConversationSpec()
		node := &ext.Node{
			Tag:      "onevra:conversation",
			Props:    map[string]any{},
			Children: func() {},
		}
		renderSpec(t, spec, node, 480, 360)
	})

	t.Run("gesture", func(t *testing.T) {
		spec := GestureSpec()
		node := &ext.Node{
			Tag:      "onevra:gesture",
			Props:    map[string]any{"fill": true},
			Children: func() {},
			Events:   map[string]bool{"pan": true, "zoom": true},
		}
		renderSpec(t, spec, node, 300, 200)
	})

	t.Run("shader-background", func(t *testing.T) {
		spec := ShaderBackgroundSpec()
		node := &ext.Node{
			Tag:      "onevra:shader-background",
			Props:    map[string]any{"intensity": 1.5, "scale": 2.0},
			Children: func() {},
		}
		renderSpec(t, spec, node, 300, 200)
	})
}

// batch2VM 是模板级测试的 ViewModel。
type batch2VM struct {
	Cat    string
	Sel    string
	Idx    int
	Open   bool
	Values []any
}

// TestBatch2Templates 验证模板加载与渲染的端到端路径（注册、槽收集、v-model）。
func TestBatch2Templates(t *testing.T) {
	src := `<template name="v" theme="onevra">
  <column fill>
    <onevra:settings v-model="cat" title="设置">
      <item category="general" category-title="通用" title="开机自启" description="登录时启动">
        <onevra:switch label="开机自启" />
      </item>
      <item category="sound" category-title="声音" title="音量" stacked>
        <onevra:slider min="0" max="100" />
      </item>
    </onevra:settings>
    <onevra:honeycomb v-model="sel">
      <item label="甲" caption="第一个" />
      <item label="乙" />
    </onevra:honeycomb>
    <onevra:carousel v-model="idx" label="轮播">
      <slide><text>第一页</text></slide>
      <slide><text>第二页</text></slide>
    </onevra:carousel>
    <onevra:chart type="bar" :labels="['一','二']">
      <series label="收入" :values="[3,5]" />
    </onevra:chart>
    <onevra:relation-graph height="160">
      <node label="A" group="g1" />
      <node label="B" group="g2" />
      <edge source="node-1" target="node-2" />
    </onevra:relation-graph>
    <onevra:tree-graph height="160">
      <node label="根" />
      <node label="叶" parent="node-1" value="10" />
    </onevra:tree-graph>
    <onevra:flow-graph v-model="sel" height="180">
      <node label="开始" description="入口" />
      <node label="结束" muted />
      <edge source="node-1" target="node-2" label="完成" />
    </onevra:flow-graph>
    <onevra:command-palette dialog v-model="open" placeholder="搜索…">
      <item title="新建" group="文件" shortcut="Ctrl+N" />
    </onevra:command-palette>
    <onevra:avatar-group max="2">
      <member status="online">张三</member>
      <member>李四</member>
      <member>王五</member>
    </onevra:avatar-group>
    <onevra:pixel-grid spacing="12" width="120" height="80">
      <text>网格之上</text>
    </onevra:pixel-grid>
    <onevra:gesture fill @pan="onPan" @zoom="onZoom">
      <text>手势区域</text>
    </onevra:gesture>
    <onevra:shader-background>
      <text>背景之上</text>
    </onevra:shader-background>
    <onevra:conversation jump-label="回到最新">
      <text>对话内容</text>
    </onevra:conversation>
    <onevra:card-stack left-label="跳过" right-label="保留">
      <card label="里斯本" />
      <card label="波尔图" />
    </onevra:card-stack>
  </column>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	vm := &batch2VM{}
	doc, err := dsl.Load(fsys, []string{"v.mgv"}, dsl.WithViewModel("v", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "v") }, 800, 3000)
	tt.Frame()
	// settings 首帧把 v-model 回写为首个分类
	if vm.Cat != "general" {
		t.Errorf("cat 应为 general，得到 %q", vm.Cat)
	}
	if r, ok := tt.Find("通用"); !ok {
		t.Error("应渲染 settings 侧边栏分类「通用」")
	} else if r.W <= 0 {
		t.Error("分类「通用」尺寸异常")
	}
	if _, ok := tt.Find("第一页"); !ok {
		t.Error("应渲染 carousel 幻灯片内容")
	}
}

func (vm *batch2VM) onPan(dx, dy float64) {}
func (vm *batch2VM) onZoom(scale float64) {}
