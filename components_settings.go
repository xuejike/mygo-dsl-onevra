package onevra

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// SettingsSpec 是 onevra 设置页（<item> 子节点声明设置项）。
//
// 每个 <item> 通过 category/section/group 属性声明所属层级（按出现顺序
// 组装，同名合并），子树渲染为该行的控件（Build）。示例：
//
//	<onevra:settings v-model="category" title="设置" @close="close">
//	  <item category="general" category-title="通用" group="startup" group-title="启动">
//	    <onevra:switch v-model="autoStart" label="开机自启" />
//	  </item>
//	</onevra:settings>
func SettingsSpec() ext.Spec {
	return ext.Spec{
		Tag:         "settings",
		Constructor: "Settings",
		Props: []ext.Prop{
			{Name: "title", Type: ext.String},
			{Name: "narrow", Type: ext.Bool},
			{Name: "hide-search", Type: ext.Bool},
			{Name: "hide-sidebar", Type: ext.Bool},
			{Name: "search-placeholder", Type: ext.String},
			{Name: "close-label", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"close"},
		Slots:  []string{"item"},
		Render: func(c *ui.Context, n *ext.Node) {
			root := ui.Box(c).Fill().MinWidth(0).MinHeight(0)
			state := ui.Local(root, "onevra.dsl.settings", func() components.SettingsState {
				return components.SettingsState{}
			})
			// v-model（string）→ 当前分类
			catPtr, _ := n.ModelPtr().(*string)
			if catPtr != nil && *catPtr != "" && *catPtr != state.Category {
				state.Category = *catPtr
			}
			categories := settingsCategories(n.SlotChildren("item"))
			opts := components.SettingsOptions{
				Narrow:            n.Bool("narrow"),
				Title:             n.Str("title"),
				SearchPlaceholder: n.Str("search-placeholder"),
				CloseLabel:        n.Str("close-label"),
				HideSearch:        n.Bool("hide-search"),
				HideSidebar:       n.Bool("hide-sidebar"),
			}
			if n.HasEvent("close") {
				opts.Close = func() { n.Emit("close") }
			}
			root.Children(func() {
				components.Settings(c, state, categories, opts)
				// 分类选择回写 v-model
				if catPtr != nil {
					*catPtr = state.Category
				}
			})
		},
	}
}

// settingsCategories 把扁平的 <item> 子节点按 category/group 属性组装为
// SettingsCategory 树（保持首次出现顺序，同 ID 合并）。
func settingsCategories(children []*ext.Child) []components.SettingsCategory {
	var categories []components.SettingsCategory
	catIndex := map[string]int{}
	groupIndex := map[string]int{}
	for i, ch := range children {
		catID := childStrOr(ch, "category", "general")
		ci, ok := catIndex[catID]
		if !ok {
			categories = append(categories, components.SettingsCategory{
				ID:          catID,
				Title:       childStrOr(ch, "category-title", catID),
				Section:     childStr(ch, "section"),
				Description: childStr(ch, "category-description"),
			})
			ci = len(categories) - 1
			catIndex[catID] = ci
		} else {
			// 后续 item 可补全首个未声明的标题/分组
			if categories[ci].Title == catID {
				if t := childStr(ch, "category-title"); t != "" {
					categories[ci].Title = t
				}
			}
			if categories[ci].Section == "" {
				categories[ci].Section = childStr(ch, "section")
			}
		}
		groupID := childStr(ch, "group")
		gkey := catID + "\x00" + groupID
		gi, ok := groupIndex[gkey]
		if !ok {
			categories[ci].Groups = append(categories[ci].Groups, components.SettingsGroup{
				ID:    groupIDOr(catID, groupID, len(categories[ci].Groups)),
				Title: childStr(ch, "group-title"),
			})
			gi = len(categories[ci].Groups) - 1
			groupIndex[gkey] = gi
		} else if t := childStr(ch, "group-title"); t != "" && categories[ci].Groups[gi].Title == "" {
			categories[ci].Groups[gi].Title = t
		}
		item := components.SettingsItem{
			ID:          childID(ch, "item", i),
			Title:       childStr(ch, "title"),
			Description: childStr(ch, "description"),
			Keywords:    childStrings(ch, "keywords"),
			Stacked:     childBool(ch, "stacked"),
		}
		if ch.HasChildren && ch.Render != nil {
			render := ch.Render
			item.Build = func(cc *ui.Context) { render() }
		}
		categories[ci].Groups[gi].Items = append(categories[ci].Groups[gi].Items, item)
	}
	return categories
}

// groupIDOr 保证组 ID 非空且组内唯一（SettingsGroup 要求 ID 非空）。
func groupIDOr(catID, groupID string, index int) string {
	if groupID != "" {
		return groupID
	}
	return catID + "-group-" + strconv.Itoa(index+1)
}
