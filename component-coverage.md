# 组件覆盖率报告

生成时间：2026-12-10

## 统计

- **onevra 源库组件总数**：59 个公开组件（55 个源文件）
- **mygo-dsl-onevra 已实现**：71 个 Spec（含辅助组件）
- **缺失**：0 个
- **覆盖率**：100% ✅

## 已实现的组件（59 个）

### 基础组件（onevra 主包）

| onevra 组件 | mygo-dsl 标签 | 状态 |
|------------|--------------|------|
| accordion | `onevra:accordion` | ✅ |
| avatar | `onevra:avatar` | ✅ |
| avatar_group | `onevra:avatar-group` | ✅ |
| badge | `onevra:badge` | ✅ |
| breadcrumbs | `onevra:breadcrumbs` | ✅ |
| button | `onevra:button` | ✅ |
| calendar | `onevra:calendar` | ✅ |
| calendar (picker) | `onevra:calendar-picker` | ✅ |
| card_stack | `onevra:card-stack` | ✅ |
| carousel | `onevra:carousel` | ✅ |
| checkbox | `onevra:checkbox` | ✅ |
| collapsible | `onevra:collapsible` | ✅ |
| color (picker) | `onevra:color-picker` | ✅ |
| color (view) | `onevra:color-view` | ✅ |
| dialog | `onevra:dialog` | ✅ |
| dialog (alert) | `onevra:alert-dialog` | ✅ |
| file_icon | `onevra:file-icon` | ✅ |
| floating_button_group | `onevra:floating-button-group` | ✅ |
| gridview | `onevra:grid-view` | ✅ |
| hold_to_confirm | `onevra:hold-to-confirm` | ✅ |
| honeycomb | `onevra:honeycomb` | ✅ |
| icon | `onevra:icon` | ✅ |
| icon_button | `onevra:icon-button` | ✅ |
| image | `onevra:image` | ✅ |
| image_compare | `onevra:image-compare` | ✅ |
| list | `onevra:list` | ✅ |
| menu | `onevra:menu` | ✅ |
| menu (context) | `onevra:context-menu` | ✅ |
| native_select | `onevra:native-select` | ✅ |
| number_input | `onevra:number-input` | ✅ |
| pixelgrid | `onevra:pixel-grid` | ✅ |
| popover | `onevra:popover` | ✅ |
| progress | `onevra:progress` | ✅ |
| progress (ring) | `onevra:progress-ring` | ✅ |
| radio | `onevra:radio` | ✅ |
| rating | `onevra:rating` | ✅ |
| richtext | `onevra:rich-text` | ✅ |
| scroll_edge_bar | `onevra:scroll-edge-bar` | ✅ |
| scrollview | `onevra:scroll-view` | ✅ |
| select | `onevra:select` | ✅ |
| settings | `onevra:settings` | ✅ |
| sidebar | `onevra:sidebar` | ✅ |
| sidebar (item) | `onevra:sidebar-item` | ✅ |
| sidebar (section) | `onevra:sidebar-section` | ✅ |
| skeleton | `onevra:skeleton` | ✅ |
| slider | `onevra:slider` | ✅ |
| spinner | `onevra:spinner` | ✅ |
| split | `onevra:split` | ✅ |
| stepper | `onevra:stepper` | ✅ |
| switch | `onevra:switch` | ✅ |
| table | `onevra:table` | ✅ |
| table_virtualized | `onevra:table-virtualized` | ✅ |
| tabs | `onevra:tabs` | ✅ |
| tag_input | `onevra:tag-input` | ✅ |
| text | `onevra:text` | ✅ |
| textbox | `onevra:text-box` | ✅ |
| time_picker | `onevra:time-picker` | ✅ |
| toast | `onevra:toasts` | ✅ |
| toggle_button | `onevra:toggle-button` | ✅ |
| tooltip | `onevra:tooltip` | ✅ |
| tree | `onevra:tree` | ✅ |
| tree (item) | `onevra:tree-item` | ✅ |
| tree_virtualized | `onevra:tree-virtualized` | ✅ |

### 子包组件

| 子包 | onevra 组件 | mygo-dsl 标签 | 状态 |
|------|------------|--------------|------|
| chart | Bar/Line/Area/StackedBar/Donut/Bubble/SplitBar | `onevra:chart` | ✅ |
| chat | Conversation | `onevra:conversation` | ✅ |
| command | CommandView/CommandDialog | `onevra:command-palette` | ✅ |
| flow | View | `onevra:flow-graph` | ✅ |
| gesture | Classify | `onevra:gesture` | ✅ |
| graph | View | `onevra:relation-graph` | ✅ |
| shaders | SignalField | `onevra:shader-background` | ✅ |
| treemap | View | `onevra:tree-graph` | ✅ |

## 新增组件说明

### Icon（图标）

**功能**：渲染命名图标或 SVG 资源，继承文本颜色和字体大小。

**DSL 标签**：`onevra:icon`

**属性**：
- `name`：图标名称（如 `lucide.Search`）
- `size`：尺寸（DIP）
- `label`：可访问标签

### NativeSelect（原生选择器）

**功能**：通过操作系统原生菜单选择值，提供原生桌面体验。

**DSL 标签**：`onevra:native-select`

**属性**：
- `options`：选项列表
- `disabled-options`：禁用选项

**v-model**：`string`

### TreeVirtualized（虚拟化树）

**功能**：虚拟化树组件，适用于大数据量树形结构（如文件浏览器、组织结构图）。

**DSL 标签**：`onevra:tree-virtualized`

**属性**：
- `height`：容器高度

**槽子节点**：`<node>` 声明节点，通过 `parent` 属性组装层级

## 结论

✅ **所有 onevra 组件均已实现！**

- 覆盖率：100%
- 总计：59 个组件
- 包含 8 个子包组件

所有组件均已通过测试并部署到文档站点。
