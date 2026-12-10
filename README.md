# mygo-dsl-onevra

onevra 组件的 mygo-dsl 扩展库，提供 onevra UI 框架的声明式 DSL 映射。

## 安装

```bash
go get github.com/xuejike/mygo-dsl-onevra
```

在宿主代码中导入以启用 onevra 命名空间：

```go
import _ "github.com/xuejike/mygo-dsl-onevra"
```

## 命名空间

导入后，模板中可使用 `onevra:` 前缀访问所有 onevra 组件：

```html
<onevra:button label="点击" variant="accent" />
<onevra:text-box v-model="name" placeholder="请输入" />
```

## 组件列表

### 操作与导航

| 标签 | 说明 |
|------|------|
| `button` | 按钮（覆盖核心标签，使用 onevra 样式） |
| `icon-button` | 图标按钮 |
| `toggle-button` | 切换按钮 |
| `hold-to-confirm` | 长按确认按钮 |
| `menu` | 菜单 |
| `context-menu` | 右键菜单 |
| `tabs` | 标签页（覆盖核心标签，使用 onevra 样式） |
| `breadcrumbs` | 面包屑导航 |
| `sidebar` | 侧边栏 |
| `sidebar-item` | 侧边栏项 |
| `sidebar-section` | 侧边栏分组 |

### 文本输入

| 标签 | 说明 |
|------|------|
| `text-box` | 文本输入框 |
| `tag-input` | 标签输入 |
| `text` | 文本显示 |
| `rich-text` | 富文本编辑器 |

### 选择与数值

| 标签 | 说明 |
|------|------|
| `checkbox` | 复选框 |
| `switch` | 开关（覆盖核心标签，使用 onevra 样式） |
| `radio` | 单选按钮 |
| `select` | 下拉选择 |
| `number-input` | 数值输入（覆盖核心标签，使用 onevra 样式） |
| `slider` | 滑块 |
| `rating` | 评分 |
| `calendar` | 日历 |
| `calendar-picker` | 日历选择器 |
| `time-picker` | 时间选择器 |
| `color-picker` | 颜色选择器 |
| `color-view` | 颜色预览 |

### 反馈与浮层

| 标签 | 说明 |
|------|------|
| `badge` | 徽章 |
| `dialog` | 对话框 |
| `alert-dialog` | 警告对话框 |
| `popover` | 弹出框 |
| `tooltip` | 工具提示 |
| `toasts` | 消息提示 |
| `progress` | 进度条 |
| `progress-ring` | 进度环 |
| `skeleton` | 骨架屏 |
| `spinner` | 加载动画 |
| `stepper` | 步骤条 |

### 布局

| 标签 | 说明 |
|------|------|
| `accordion` | 手风琴 |
| `collapsible` | 可折叠面板 |
| `split` | 分割面板 |
| `scroll-view` | 滚动视图 |
| `scroll-edge-bar` | 滚动边缘栏 |

### 内容

| 标签 | 说明 |
|------|------|
| `avatar` | 头像 |
| `image` | 图像 |
| `image-compare` | 图像对比 |
| `file-icon` | 文件图标 |
| `list` | 列表 |
| `grid-view` | 网格视图 |
| `tree` | 树 |
| `tree-item` | 树项 |
| `table` | 表格 |
| `table-virtualized` | 虚拟化表格 |

## compat 包

`compat` 子包提供与核心库同名标签的自动覆盖。导入即可生效：

```go
import _ "github.com/xuejike/mygo-dsl-onevra/compat"
```

导入后，无前缀的 `button`、`switch`、`tabs`、`number-input` 将使用 onevra 样式渲染。

## 主题

onevra 组件使用 onevra 内置主题。如需自定义，可通过 `dsl.RegisterTheme` 注册主题。

## 属性隔离

当使用 `onevra:tabs` 等标签时，只能使用 onevra 版本支持的属性。如果误用核心库专有属性（如 `underline`），加载时会报错并提示可用属性。

## 第二批组件（暂未实现）

以下组件属于后续批次，使用时会提示"后续批次"：

- `settings` - 设置页
- `honeycomb` - 蜂窝布局
- `card-stack` - 卡片堆叠
- `carousel` - 轮播
- `floating-button-group` - 浮动按钮组
- `avatar-group` - 头像组
- `pixel-grid` - 像素网格
- `chart` - 图表
- `relation-graph` - 关系图
- `tree-graph` - 树图
- `flow-graph` - 流程图
- `command-palette` - 命令面板
- `gesture` - 手势
- `conversation` - 对话
- `shader-background` - 着色器背景

## 许可证

MIT
