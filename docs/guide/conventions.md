# 属性、v-model 与事件

本页汇总本库所有组件共用的约定。单个组件的专有属性见[组件参考](/components/)。

## 通用布局属性

大多数组件（`button`、`icon-button`、`text-box`、`menu`、`breadcrumbs`、`sidebar` 系列、`number-input`、`pixel-grid`、`gesture` 等）声明了同一组布局属性，由 `ext.Node.Layout` 统一应用到底层元素：

| 属性 | 类型 | 说明 |
|------|------|------|
| `padding` | 浮点列表 | 内边距，1~4 个值：`padding="16"`、`padding="12 18"` |
| `gap` | float | 子元素间距 |
| `grow` | float | 占据剩余空间权重 |
| `fill` | bool | 填满可用空间（无值属性，写 `fill` 即可） |
| `width` / `height` | float | 固定宽 / 高 |
| `radius` | float | 圆角半径 |
| `background` | color | 背景色（色名或 `#hex`） |
| `border` | color | 1px 边框色 |
| `tooltip` | string | 悬浮提示 |
| `disabled` | bool | 禁用 |
| `hidden` | bool | 隐藏 |

后文各组件的属性表中，「+ 通用布局属性」即指上表。

## v-model

有状态组件通过 `v-model` 与 ViewModel 字段双向绑定。各组件的模型类型：

| 模型类型 | Go 字段类型 | 组件示例 |
|---------|------------|---------|
| string | `string` | `switch` 之外的文本类：`text-box`、`radio`（组值）、`select`、`honeycomb`（选中 ID）、`flow-graph`（选中节点）、`settings`（当前分类） |
| int | `int` | `tabs`、`rating`、`carousel`（当前页） |
| float64 | `float64` | `slider`、`number-input`、`image-compare` |
| float32 | `float32` | `split`（分割位置） |
| bool | `bool` | `switch`、`checkbox`、`toggle-button`、`hold-to-confirm`、`collapsible`、`dialog`、`alert-dialog`、`popover`、`tree-item`、`command-palette`（对话框开合） |
| []string | `[]string` | `tag-input` |
| time.Time | `time.Time` | `calendar`、`calendar-picker`、`time-picker` |
| ui.Color | `ui.Color` | `color-picker`、`color-view` |

```go
type VM struct {
    Muted  bool    `mgv:"muted"`
    Volume float64 `mgv:"volume"`
}
```

```vue
<onevra:switch v-model="muted" label="静音" />
<onevra:slider v-model="volume" min="0" max="100" />
```

未绑定 v-model 时，组件使用帧内临时值渲染（不会 panic），但状态不保留。

## 事件

事件用 `@名字="动作"` 绑定 ViewModel 方法。带参数的事件（如 `@decide="onDecide"`）要求方法签名匹配参数表：

| 组件 | 事件 | 参数 |
|------|------|------|
| `button` `icon-button` `sidebar-item` | `@click` | 无 |
| `floating-button-group` | `@click` | 按钮 ID（string） |
| `menu` `context-menu` | `@select` | 菜单项文本（string） |
| `text-box` | `@change` / `@submit` | 无 |
| `toggle-button` | `@change` | 无 |
| `alert-dialog` | `@confirm` / `@cancel` | 无（确认 / 取消或 Esc 关闭） |
| `honeycomb` | `@choose` | 选中项 ID（string） |
| `honeycomb` | `@press` | 无 |
| `card-stack` | `@decide` | `(id string, decision string)`，decision 为 `"left"` / `"right"` |
| `card-stack` | `@undo` | 被撤回的卡片 ID（string） |
| `card-stack` | `@reset` | 无 |
| `carousel` | `@change` | 当前页索引（int） |
| `relation-graph` `tree-graph` `flow-graph` | `@open` | 节点 ID（string） |
| `flow-graph` | `@select` | 节点 ID（string，`""` 表示点空白取消选中） |
| `command-palette` | `@activate` | 命令 ID（string） |
| `settings` | `@close` | 无（关闭按钮） |
| `gesture` | `@pan` | `(dx, dy float64)` |
| `gesture` | `@zoom` | `(scale float64)` |

::: tip 状态变化优先用 v-model
`switch`、`number-input`、`hold-to-confirm`、`breadcrumbs`、`tag-input`、`slider` 等组件的交互结果通过 v-model 绑定字段回流（部分事件名已声明但当前不派发）。需要在变化时执行逻辑，请使用 ViewModel 的字段变更回调 `On<字段名>Changed()`（见 [mygo-dsl · ViewModel 绑定](https://xuejike.github.io/mygo-dsl/guide/viewmodel)）。
:::

```go
func (vm *VM) OnDecide(id, decision string) {
    fmt.Println(id, decision) // lisbon right
}
```

```vue
<onevra:card-stack @decide="onDecide">
  <card id="lisbon" label="里斯本" />
</onevra:card-stack>
```

## 颜色属性

`color` 类型属性（`background`、`border`、`ring`、`accent`……）接受：

- 静态色名或十六进制：`background="surface"`、`color="#718eac"`；
- 动态表达式求值为 `ui.Color`：`:color="theme.accent"`。

槽子节点上的颜色（如 `<slice color="#b09b67">`）支持 `#rgb` / `#rgba` / `#rrggbb` / `#rrggbbaa` 十六进制或动态 `ui.Color` 值。

## 数组属性

- 组件属性：`:labels="['一','二']"`（动态）或 `labels="一,二"` / `labels="一 二"`（静态字符串，逗号或空白分隔）；
- 槽子节点的 `values` 等数值数组同理：`:values="[3,5,4]"` 或 `values="3 5 4"`。
