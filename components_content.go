package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// AvatarSpec onevra 头像。
func AvatarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "avatar",
		Constructor: "Avatar",
		Props: []ext.Prop{
			{Name: "name", Type: ext.String},
			{Name: "size", Type: ext.Float},
			{Name: "status", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			name := n.Str("name")
			size := n.Float("size")
			status := n.Str("status")
			opts := components.AvatarOptions{}
			if size > 0 {
				opts.Size = float32(size)
			}
			switch status {
			case "online":
				opts.Status = components.AvatarOnline
			case "offline":
				opts.Status = components.AvatarOffline
			}
			components.Avatar(c, name, opts)
		},
	}
}

// ImageSpec onevra 图像。
func ImageSpec() ext.Spec {
	return ext.Spec{
		Tag:         "image",
		Constructor: "Image",
		Props: []ext.Prop{
			{Name: "src", Type: ext.String},
			{Name: "alt", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			// 暂时使用空图像源，后续可扩展
			var source ui.ImageSource
			components.Image(c, source)
		},
	}
}

// ImageCompareSpec onevra 图像对比。
func ImageCompareSpec() ext.Spec {
	return ext.Spec{
		Tag:         "image-compare",
		Constructor: "ImageCompare",
		Props: []ext.Prop{
			{Name: "orientation", Type: ext.String},
			{Name: "before-label", Type: ext.String},
			{Name: "after-label", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Slots:  []string{"before", "after"},
		Render: func(c *ui.Context, n *ext.Node) {
			// ModelFloat 绑定为 *float64，上游 ImageCompare 需要 *float32：桥接并回写
			model, _ := n.ModelPtr().(*float64)
			pos := float32(50)
			if model != nil {
				pos = float32(*model)
			}
			orientation := n.Str("orientation")
			beforeLabel := n.Str("before-label")
			afterLabel := n.Str("after-label")
			opts := components.ImageCompareOptions{}
			switch orientation {
			case "vertical":
				opts.Orientation = components.Vertical
			default:
				opts.Orientation = components.Horizontal
			}
			if beforeLabel != "" {
				opts.BeforeLabel = beforeLabel
			}
			if afterLabel != "" {
				opts.AfterLabel = afterLabel
			}
			before := n.Slot("before")
			after := n.Slot("after")
			beforeFn := func() {}
			if before != nil {
				beforeFn = before
			}
			afterFn := func() {}
			if after != nil {
				afterFn = after
			}
			components.ImageCompare(c, &pos, beforeFn, afterFn, opts)
			if model != nil {
				*model = float64(pos)
			}
		},
	}
}

// FileIconSpec onevra 文件图标。
func FileIconSpec() ext.Spec {
	return ext.Spec{
		Tag:         "file-icon",
		Constructor: "FileIcon",
		Props: []ext.Prop{
			{Name: "name", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			name := n.Str("name")
			components.FileIcon(c, name)
		},
	}
}

// IconSpec onevra 图标（命名图标或 SVG 资源）。
func IconSpec() ext.Spec {
	return ext.Spec{
		Tag:         "icon",
		Constructor: "Icon",
		Props: []ext.Prop{
			{Name: "name", Type: ext.String},
			{Name: "size", Type: ext.Float},
			{Name: "label", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			name := n.Str("name")
			if name == "" {
				// 无名称时渲染空占位
				ui.Box(c).Size(16, 16)
				return
			}
			// 安全获取 SVG 资源，不存在时渲染占位
			var svg *ui.SVG
			func() {
				defer func() { recover() }()
				svg = n.SVG("", name)
			}()
			if svg == nil {
				// 资源不存在时渲染占位框
				t := c.Theme()
				ui.Box(c).Size(16, 16).Radius(2).Background(t.Border)
				return
			}
			el := components.Icon(c, svg)
			if size := n.Float("size"); size > 0 {
				el.Size(float32(size), float32(size))
			}
			if label := n.Str("label"); label != "" {
				el.Label(label)
			}
		},
	}
}

// ListSpec onevra 列表。
func ListSpec() ext.Spec {
	return ext.Spec{
		Tag:         "list",
		Constructor: "List",
		Props: []ext.Prop{
			{Name: "count", Type: ext.Int},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			count := n.Int("count")
			// 暂时使用 nil 作为 ListState，后续可扩展
			components.List(c, nil, count, func(i int) {
				if n.Children != nil {
					n.WithScope(map[string]any{"i": i}, n.Children)
				}
			})
		},
	}
}

// GridViewSpec onevra 网格视图。
func GridViewSpec() ext.Spec {
	return ext.Spec{
		Tag:         "grid-view",
		Constructor: "GridView",
		Props: []ext.Prop{
			{Name: "count", Type: ext.Int},
			{Name: "min-width", Type: ext.Float},
			{Name: "height", Type: ext.Float},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			count := n.Int("count")
			minWidth := n.Float("min-width")
			height := n.Float("height")
			if minWidth == 0 {
				minWidth = 100
			}
			if height == 0 {
				height = 100
			}
			// 暂时使用 nil 作为 GridState，后续可扩展
			components.GridView(c, nil, count, float32(minWidth), float32(height), func(i int) {
				if n.Children != nil {
					n.WithScope(map[string]any{"i": i}, n.Children)
				}
			})
		},
	}
}

// TreeSpec onevra 树。
func TreeSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tree",
		Constructor: "Tree",
		Render: func(c *ui.Context, n *ext.Node) {
			components.Tree(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}

// TreeItemSpec onevra 树项。
func TreeItemSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tree-item",
		Constructor: "TreeItem",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "selected", Type: ext.Bool},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			selected := n.Bool("selected")
			open := boolPtr(n)
			components.TreeItem(c, label, open, selected, func() {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}

// TableSpec onevra 表格。
func TableSpec() ext.Spec {
	return ext.Spec{
		Tag:         "table",
		Constructor: "Table",
		Props: []ext.Prop{
			{Name: "columns", Type: ext.Strings},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			columns := n.Strings("columns")
			var tableColumns []ui.TableColumn
			for _, col := range columns {
				tableColumns = append(tableColumns, ui.TableColumn{Title: col})
			}
			// 暂时使用 nil 作为 TableState，后续可扩展
			components.Table(c, nil, tableColumns, func() {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}

// TableVirtualizedSpec onevra 虚拟化表格。
func TableVirtualizedSpec() ext.Spec {
	return ext.Spec{
		Tag:         "table-virtualized",
		Constructor: "TableVirtualized",
		Props: []ext.Prop{
			{Name: "columns", Type: ext.Strings},
			{Name: "count", Type: ext.Int},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			columns := n.Strings("columns")
			count := n.Int("count")
			var tableColumns []ui.TableColumn
			for _, col := range columns {
				tableColumns = append(tableColumns, ui.TableColumn{Title: col})
			}
			// 暂时使用 nil 作为 TableVirtualizedState，后续可扩展
			components.TableVirtualized(c, nil, tableColumns, count, func(row, col int) {
				if n.Children != nil {
					n.WithScope(map[string]any{"row": row, "col": col}, n.Children)
				}
			})
		},
	}
}

// TreeVirtualizedSpec onevra 虚拟化树（大数据量树形结构）。
// <node> 子节点用 parent 属性组装层级；子树作为行内容，缺省渲染 label。
func TreeVirtualizedSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tree-virtualized",
		Constructor: "TreeVirtualized",
		Props: []ext.Prop{
			{Name: "height", Type: ext.Float},
		},
		Slots: []string{"node"},
		Render: func(c *ui.Context, n *ext.Node) {
			children := n.SlotChildren("node")
			if len(children) == 0 {
				return
			}
			// 组装扁平节点为树结构
			type nodeData struct {
				id     string
				label  string
				parent string
				render func()
			}
			nodes := make([]nodeData, 0, len(children))
			nodeMap := make(map[string]*nodeData)
			for i, ch := range children {
				id := childID(ch, "node", i)
				nd := nodeData{
					id:     id,
					label:  childStrOr(ch, "label", id),
					parent: childStr(ch, "parent"),
				}
				if ch.HasChildren && ch.Render != nil {
					render := ch.Render
					nd.render = func() { render() }
				}
				nodes = append(nodes, nd)
				nodeMap[id] = &nodes[len(nodes)-1]
			}
			// 找出根节点
			roots := make([]string, 0)
			for _, nd := range nodes {
				if nd.parent == "" || nodeMap[nd.parent] == nil {
					roots = append(roots, nd.id)
				}
			}
			// 构建 children 函数
			childrenOf := make(map[string][]string)
			for _, nd := range nodes {
				if nd.parent != "" {
					if _, ok := nodeMap[nd.parent]; ok {
						childrenOf[nd.parent] = append(childrenOf[nd.parent], nd.id)
					}
				}
			}
			getChildren := func(id string) []string {
				return childrenOf[id]
			}
			// 状态管理
			root := ui.Box(c).FillWidth().MinWidth(0)
			if h := n.Float("height"); h > 0 {
				root.Height(float32(h))
			} else {
				root.Grow(1).MinHeight(0)
			}
			state := ui.Local(root, "onevra.dsl.tree-virtualized", func() components.TreeVirtualizedState[string] {
				return components.TreeVirtualizedState[string]{}
			})
			root.Children(func() {
				components.TreeVirtualized(c, state, roots, getChildren, func(id string) {
					nd := nodeMap[id]
					if nd == nil {
						return
					}
					if nd.render != nil {
						nd.render()
					} else {
						components.Text(c, nd.label).SingleLine()
					}
				})
			})
		},
	}
}
