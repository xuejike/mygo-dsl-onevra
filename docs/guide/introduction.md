# 简介

**mygo-dsl-onevra** 是 [onevra](https://github.com/oneo-me/onevra) 组件库的 [mygo-dsl](https://xuejike.github.io/mygo-dsl/) 扩展库。导入即完成三件事：

1. 声明 `onevra` 扩展命名空间（模板中可用 `onevra:` 前缀标签）；
2. 注册 60+ 个 onevra 组件的声明式 Spec；
3. 注册 `"onevra"` 主题（模板 `theme="onevra"` 使用）。

```go
import _ "github.com/xuejike/mygo-dsl-onevra"
```

## 三个项目的关系

| 项目 | 角色 | 链接 |
|------|------|------|
| [mygo](https://github.com/egoist/mygo) | Go 桌面 UI 框架：窗口、渲染、基础控件（`ui.Column`、`ui.Button`…） | GitHub |
| [onevra](https://github.com/oneo-me/onevra) | 构建于 mygo 之上的组件库与设计语言：`components.Button`、`chart.Bar`、`Settings`… | GitHub |
| [mygo-dsl](https://xuejike.github.io/mygo-dsl/) | Vue 风格声明式 DSL：`.mgv` 模板解析、加载期校验、ViewModel 绑定、逐帧渲染 | 文档站 |
| **mygo-dsl-onevra** | 本库：把 onevra 组件映射为 mygo-dsl 的 `onevra:` 标签 | GitHub |

数据流：

```
.mgv 模板 ──(mygo-dsl 解析/校验)──► render.Node ──(ext.Spec.Render)──► onevra 组件 ──► mygo ui.Element
```

- **mygo-dsl** 负责模板语法（插值、`:prop`、`@event`、`v-if/v-for/v-model`）、ViewModel 绑定与加载期校验；
- **本库**只负责「onevra 组件如何被声明与调用」——每个组件是一个 `ext.Spec`（属性表、v-model 声明、事件、槽子节点、渲染函数）；
- **onevra / mygo** 负责真正的绘制与交互。

## 为什么用扩展库而不是核心组件

mygo-dsl 核心只映射 mygo 的基础控件（`column`、`row`、`text`、`button`、`text-input`……）。onevra 的高级组件（对话框、图表、设置页、命令面板、力导向图……）由本库以命名空间形式提供：

- **不污染核心命名空间**：`onevra:button` 与核心 `button` 并存，互不干扰；
- **属性隔离**：`onevra:` 标签只接受 onevra 版本声明的属性，误用核心库专有属性时 Load 阶段报错并提示可用属性；
- **可选覆盖**：需要旧代码保持 onevra 外观时，导入 `compat` 子包即可让无前缀的 `button`/`switch`/`tabs`/`number-input` 渲染为 onevra 样式（见[命名空间与 compat](/guide/namespace)）。

## 组件规模

| 分类 | 数量 | 代表组件 |
|------|------|---------|
| [操作与导航](/components/actions-nav) | 11 | `button` `menu` `tabs` `sidebar` `breadcrumbs` |
| [文本输入](/components/text-input) | 4 | `text-box` `tag-input` `rich-text` |
| [选择与数值](/components/selection) | 12 | `select` `slider` `calendar` `color-picker` |
| [反馈与浮层](/components/feedback) | 11 | `dialog` `popover` `toasts` `stepper` |
| [布局](/components/layout) | 5 | `split` `accordion` `scroll-view` |
| [内容](/components/content) | 10 | `table` `tree` `grid-view` `avatar` |
| [设置页](/components/settings) | 1 | `settings` |
| [展示组件](/components/showcase) | 6 | `honeycomb` `card-stack` `carousel` |
| [数据可视化](/components/datavis) | 4 | `chart` `relation-graph` `tree-graph` `flow-graph` |
| [交互与背景](/components/interactive) | 4 | `command-palette` `conversation` `shader-background` |

## 许可

MIT。
