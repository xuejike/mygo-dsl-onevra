package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components/chart"
	"github.com/oneo-me/onevra/source/components/flow"
	"github.com/oneo-me/onevra/source/components/graph"
	"github.com/oneo-me/onevra/source/components/treemap"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// ChartSpec 是 onevra 图表。
//
// type 决定图型：bar/line/area/stacked-bar 用 <series> 子节点提供数据系列
// （labels 属性给出类目轴），donut/bubble/split-bar 用 <slice> 子节点提供
// 分类切片。示例：
//
//	<onevra:chart type="bar" :labels="['一','二','三']">
//	  <series label="收入" :values="[3,5,4]" />
//	</onevra:chart>
//	<onevra:chart type="donut">
//	  <slice label="桌面" value="52" />
//	  <slice label="移动" value="48" color="#718eac" />
//	</onevra:chart>
func ChartSpec() ext.Spec {
	return ext.Spec{
		Tag:         "chart",
		Constructor: "chart.Bar/Line/Area/StackedBar/Donut/Bubble/SplitBar",
		Props: []ext.Prop{
			{Name: "type", Type: ext.String},
			{Name: "labels", Type: ext.Strings},
			{Name: "plot-height", Type: ext.Float},
			{Name: "hide-legend", Type: ext.Bool},
			{Name: "label", Type: ext.String},
			{Name: "description", Type: ext.String},
			{Name: "empty-text", Type: ext.String},
		},
		Slots: []string{"series", "slice"},
		Render: func(c *ui.Context, n *ext.Node) {
			opts := chart.Options{
				Label:       n.Str("label"),
				Description: n.Str("description"),
				EmptyText:   n.Str("empty-text"),
				PlotHeight:  float32(n.Float("plot-height")),
				HideLegend:  n.Bool("hide-legend"),
			}
			kind := n.Str("type")
			switch kind {
			case "donut", "bubble", "split-bar":
				children := n.SlotChildren("slice")
				data := make([]chart.Slice, 0, len(children))
				for i, ch := range children {
					id := childID(ch, "slice", i)
					data = append(data, chart.Slice{
						ID:    id,
						Label: childStrOr(ch, "label", id),
						Value: childFloat(ch, "value", 0),
						Color: childColor(ch, "color"),
					})
				}
				switch kind {
				case "donut":
					chart.Donut(c, nil, data, opts)
				case "bubble":
					chart.Bubble(c, nil, data, opts)
				default:
					chart.SplitBar(c, nil, data, opts)
				}
			default:
				children := n.SlotChildren("series")
				data := chart.Data{Labels: n.Strings("labels")}
				for i, ch := range children {
					id := childID(ch, "series", i)
					data.Series = append(data.Series, chart.Series{
						ID:     id,
						Label:  childStrOr(ch, "label", id),
						Values: childFloats(ch, "values"),
						Color:  childColor(ch, "color"),
					})
				}
				switch kind {
				case "line":
					chart.Line(c, nil, data, opts)
				case "area":
					chart.Area(c, nil, data, opts)
				case "stacked-bar":
					chart.StackedBar(c, nil, data, opts)
				default:
					chart.Bar(c, nil, data, opts)
				}
			}
		},
	}
}

// RelationGraphSpec 是 onevra 力导向关系图（<node>/<edge> 子节点声明数据）。
// @open 在双击 openable 节点时携带节点 ID 触发；未设置 height 时填满父容器。
func RelationGraphSpec() ext.Spec {
	return ext.Spec{
		Tag:         "relation-graph",
		Constructor: "graph.View",
		Props: []ext.Prop{
			{Name: "height", Type: ext.Float},
			{Name: "label", Type: ext.String},
			{Name: "empty-text", Type: ext.String},
			{Name: "hover-depth", Type: ext.Int},
		},
		Events: []string{"open"},
		Slots:  []string{"node", "edge"},
		Render: func(c *ui.Context, n *ext.Node) {
			var data graph.Data
			for i, ch := range n.SlotChildren("node") {
				id := childID(ch, "node", i)
				data.Nodes = append(data.Nodes, graph.Node{
					ID:         id,
					Label:      childStrOr(ch, "label", id),
					Group:      childStr(ch, "group"),
					Weight:     childFloat(ch, "weight", 0),
					Size:       float32(childFloat(ch, "size", 0)),
					Color:      childColor(ch, "color"),
					LabelColor: childColor(ch, "label-color"),
					// 绑定了 @open 时默认全部可打开，也可用 openable 显式声明
					Openable: childBool(ch, "openable") || n.HasEvent("open"),
				})
			}
			for _, ch := range n.SlotChildren("edge") {
				e := graph.Edge{
					Source: childStr(ch, "source"),
					Target: childStr(ch, "target"),
				}
				e.Style.Width = float32(childFloat(ch, "width", 0))
				e.Style.Color = childColor(ch, "color")
				if d := childFloat(ch, "distance", 0); d > 0 {
					e.Style.Distance = d
				}
				data.Edges = append(data.Edges, e)
			}
			opts := graph.Options{
				Label:      n.Str("label"),
				EmptyText:  n.Str("empty-text"),
				Height:     float32(n.Float("height")),
				HoverDepth: n.Int("hover-depth"),
			}
			if n.HasEvent("open") {
				opts.Open = func(id string) { n.Emit("open", id) }
			}
			graph.View(c, nil, data, opts)
		},
	}
}

// TreeGraphSpec 是 onevra 矩形树图（<node> 子节点声明层级，parent 指向父节点 id）。
// @open 在打开叶子节点时携带 ID 触发；未设置 height 时填满父容器。
func TreeGraphSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tree-graph",
		Constructor: "treemap.View",
		Props: []ext.Prop{
			{Name: "height", Type: ext.Float},
			{Name: "label", Type: ext.String},
			{Name: "description", Type: ext.String},
			{Name: "hide-header", Type: ext.Bool},
			{Name: "measure-label", Type: ext.String},
			{Name: "empty-text", Type: ext.String},
		},
		Events: []string{"open"},
		Slots:  []string{"node"},
		Render: func(c *ui.Context, n *ext.Node) {
			nodes := treemapNodes(n.SlotChildren("node"))
			opts := treemap.Options{
				Label:        n.Str("label"),
				Description:  n.Str("description"),
				EmptyText:    n.Str("empty-text"),
				Height:       float32(n.Float("height")),
				HideHeader:   n.Bool("hide-header"),
				MeasureLabel: n.Str("measure-label"),
			}
			if n.HasEvent("open") {
				opts.Open = func(id string) { n.Emit("open", id) }
			}
			treemap.View(c, nil, nodes, opts)
		},
	}
}

// treemapNodes 把扁平的 <node>（parent 属性）组装为 treemap 层级。
// 先自底向上填充 Children，再拷贝为值树；parent 环或悬空引用按根节点处理。
func treemapNodes(children []*ext.Child) []treemap.Node {
	type pending struct {
		node   *treemap.Node
		parent string
	}
	items := make([]pending, 0, len(children))
	byID := make(map[string]*treemap.Node, len(children))
	for i, ch := range children {
		id := childID(ch, "node", i)
		if _, dup := byID[id]; dup {
			continue // ID 重复：保留首个
		}
		nd := treemap.Node{
			ID:      id,
			Label:   childStrOr(ch, "label", id),
			Caption: childStr(ch, "caption"),
			Value:   childFloat(ch, "value", 0),
			Measure: childFloat(ch, "measure", 0),
			Color:   childColor(ch, "color"),
		}
		byID[id] = &nd
		items = append(items, pending{node: &nd, parent: childStr(ch, "parent")})
	}
	childOf := map[string][]*treemap.Node{}
	var roots []*treemap.Node
	for _, it := range items {
		if _, ok := byID[it.parent]; ok && it.parent != it.node.ID {
			childOf[it.parent] = append(childOf[it.parent], it.node)
			continue
		}
		roots = append(roots, it.node)
	}
	// 自底向上组装：visited 防环
	visited := map[string]bool{}
	var build func(nd *treemap.Node)
	build = func(nd *treemap.Node) {
		if visited[nd.ID] {
			return
		}
		visited[nd.ID] = true
		for _, c := range childOf[nd.ID] {
			build(c)
			nd.Children = append(nd.Children, *c)
		}
	}
	out := make([]treemap.Node, 0, len(roots))
	for _, r := range roots {
		build(r)
		out = append(out, *r)
	}
	return out
}

// FlowGraphSpec 是 onevra 流程图（<node>/<edge> 子节点声明数据，自动布局）。
// v-model（string）双向绑定选中节点；@select/@open 分别在单击/双击节点时携带 ID 触发。
// <node> 提供 label/description 属性时渲染默认卡片；提供子树时以子树为节点内容。
func FlowGraphSpec() ext.Spec {
	return ext.Spec{
		Tag:         "flow-graph",
		Constructor: "flow.View",
		Props: []ext.Prop{
			{Name: "direction", Type: ext.String},
			{Name: "height", Type: ext.Float},
			{Name: "node-gap", Type: ext.Float},
			{Name: "rank-gap", Type: ext.Float},
			{Name: "label", Type: ext.String},
			{Name: "empty-text", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"select", "open"},
		Slots:  []string{"node", "edge"},
		Render: func(c *ui.Context, n *ext.Node) {
			var data flow.Data
			for i, ch := range n.SlotChildren("node") {
				id := childID(ch, "node", i)
				label := childStrOr(ch, "label", id)
				nd := flow.Node{
					ID:     id,
					Label:  label,
					Width:  float32(childFloat(ch, "width", 0)),
					Height: float32(childFloat(ch, "height", 0)),
					Muted:  childBool(ch, "muted"),
				}
				description := childStr(ch, "description")
				if ch.HasChildren && ch.Render != nil {
					// 自定义子树作为节点内容
					render := ch.Render
					nd.Content = func(cc *ui.Context) { render() }
				} else {
					// 默认卡片
					nd.Content = func(cc *ui.Context) {
						flow.Card(cc, flow.CardOptions{Title: label, Description: description})
					}
				}
				data.Nodes = append(data.Nodes, nd)
			}
			for _, ch := range n.SlotChildren("edge") {
				data.Edges = append(data.Edges, flow.Edge{
					Source: childStr(ch, "source"),
					Target: childStr(ch, "target"),
					Label:  childStr(ch, "label"),
					Dashed: childBool(ch, "dashed"),
					Color:  childColor(ch, "color"),
					Width:  float32(childFloat(ch, "width", 0)),
				})
			}
			opts := flow.Options{
				Label:     n.Str("label"),
				EmptyText: n.Str("empty-text"),
				Height:    float32(n.Float("height")),
				NodeGap:   float32(n.Float("node-gap")),
				RankGap:   float32(n.Float("rank-gap")),
			}
			switch n.Str("direction") {
			case "left-to-right", "ltr":
				opts.Direction = flow.LeftToRight
			default:
				opts.Direction = flow.TopToBottom
			}
			if ptr, ok := n.ModelPtr().(*string); ok && ptr != nil {
				opts.Selected = *ptr
				opts.Select = func(id string) {
					*ptr = id
					n.Emit("select", id)
				}
			} else if n.HasEvent("select") {
				opts.Select = func(id string) { n.Emit("select", id) }
			}
			if n.HasEvent("open") {
				opts.Open = func(id string) { n.Emit("open", id) }
			}
			flow.View(c, nil, data, opts)
		},
	}
}
