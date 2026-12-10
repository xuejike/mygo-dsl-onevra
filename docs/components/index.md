# 组件总览

全部组件以 `onevra:` 前缀使用（导入 [compat](/guide/namespace#compat-覆盖层) 后，`button` / `switch` / `tabs` / `number-input` 也可无前缀使用）。通用约定见[属性、v-model 与事件](/guide/conventions)与[槽子节点](/guide/slot-children)。

标注 ★ 的标签与核心库同名，使用 onevra 样式渲染。

## 操作与导航 → [详情](/components/actions-nav)

| 标签 | 说明 |
|------|------|
| `button` ★ | 按钮（primary/outline/secondary/ghost） |
| `icon-button` | 图标按钮 |
| `toggle-button` | 切换按钮 |
| `hold-to-confirm` | 长按确认按钮 |
| `menu` | 菜单按钮（`<menu-item>` / `<menu-separator>`） |
| `context-menu` | 右键菜单 |
| `tabs` ★ | 标签页（underline/segmented） |
| `breadcrumbs` | 面包屑导航 |
| `sidebar` / `sidebar-item` / `sidebar-section` | 侧边栏套件 |

## 文本输入 → [详情](/components/text-input)

| 标签 | 说明 |
|------|------|
| `text-box` | 文本输入框（多行/只读） |
| `tag-input` | 标签输入 |
| `text` | 文本显示 |
| `rich-text` | 富文本（span 数组） |

## 选择与数值 → [详情](/components/selection)

| 标签 | 说明 |
|------|------|
| `checkbox` | 复选框 |
| `switch` ★ | 开关 |
| `radio` | 单选按钮（字符串组值） |
| `select` | 下拉选择 |
| `native-select` | 原生选择器（操作系统菜单） |
| `number-input` ★ | 数值输入 |
| `slider` | 滑块 |
| `rating` | 评分 |
| `calendar` / `calendar-picker` / `time-picker` | 日历与时间 |
| `color-picker` / `color-view` | 颜色 |

## 反馈与浮层 → [详情](/components/feedback)

| 标签 | 说明 |
|------|------|
| `badge` | 徽章 |
| `dialog` / `alert-dialog` | 对话框 |
| `popover` / `tooltip` | 弹出框 / 工具提示 |
| `toasts` | 消息提示宿主 |
| `progress` / `progress-ring` | 进度条 / 进度环 |
| `skeleton` / `spinner` | 骨架屏 / 加载动画 |
| `stepper` | 步骤条 |

## 布局 → [详情](/components/layout)

| 标签 | 说明 |
|------|------|
| `accordion` | 手风琴 |
| `collapsible` | 可折叠面板 |
| `split` | 分割面板 |
| `scroll-view` | 滚动视图 |
| `scroll-edge-bar` | 滚动边缘栏 |

## 内容 → [详情](/components/content)

| 标签 | 说明 |
|------|------|
| `avatar` | 头像 |
| `image` / `image-compare` | 图像 / 图像对比 |
| `file-icon` | 文件图标 |
| `icon` | 图标（命名图标） |
| `list` / `grid-view` | 列表 / 网格视图 |
| `tree` / `tree-item` | 树 |
| `tree-virtualized` | 虚拟化树（大数据量） |
| `table` / `table-virtualized` | 表格 / 虚拟化表格 |

## 进阶组件

| 分类 | 标签 | 详情 |
|------|------|------|
| 设置页 | `settings` | [详情](/components/settings) |
| 展示 | `honeycomb` `card-stack` `carousel` `floating-button-group` `avatar-group` `pixel-grid` | [详情](/components/showcase) |
| 数据可视化 | `chart` `relation-graph` `tree-graph` `flow-graph` | [详情](/components/datavis) |
| 交互与背景 | `command-palette` `conversation` `gesture` `shader-background` | [详情](/components/interactive) |
