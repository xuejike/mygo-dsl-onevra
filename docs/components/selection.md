# 选择与数值

## checkbox

复选框。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 标签文字 |

- **v-model**：`bool`

```vue
<onevra:checkbox v-model="agreed" label="我已阅读并同意条款" />
```

## switch

开关。`hide-label` 隐藏标签文字（仍作为可访问名称）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 标签文字 |
| `hide-label` | bool | 不显示标签 |

- **v-model**：`bool`

```vue
<onevra:switch v-model="autoStart" label="开机自启" />
```

::: tip 兼容说明
导入 compat 子包后，无前缀 `<switch>` 同样渲染为本组件。
:::

## radio

单选按钮。同组 radio 共享一个 `string` 模型，`value` 为该按钮代表的值。

| 属性 | 类型 | 说明 |
|------|------|------|
| `value` | string | 选中时写入模型的值 |
| `label` | string | 标签文字 |

- **v-model**：`string`（组值）

```vue
<onevra:radio v-model="mode" value="light" label="浅色" />
<onevra:radio v-model="mode" value="dark" label="深色" />
```

## select

下拉选择。`options` 为字符串数组，选中值即选项文本。

| 属性 | 类型 | 说明 |
|------|------|------|
| `options` | string[] | 选项列表：`:options="['低','中','高']"` 或 `options="低,中,高"` |

- **v-model**：`string`

```vue
<onevra:select v-model="quality" :options="['低', '中', '高']" />
```

## native-select

原生选择器（操作系统菜单）。与 `select` 的区别是使用操作系统原生菜单而非自定义弹出层。

| 属性 | 类型 | 说明 |
|------|------|------|
| `options` | string[] | 选项列表 |
| `disabled-options` | string[] | 禁用选项：`:disabled-options="['低']"` |

- **v-model**：`string`

```vue
<onevra:native-select v-model="priority" :options="['低', '中', '高']" />
```

## number-input

数值输入（带步进按钮），支持拖动刷洗。

| 属性 | 类型 | 说明 |
|------|------|------|
| `min` / `max` | float | 取值范围（默认 0~100） |
| `step` | float | 步进（默认 1） |
| `width` | float | 宽度 |
| + [通用布局属性](/guide/conventions#通用布局属性) | | |

- **v-model**：`float64`（超出范围时自动收敛到 min）

```vue
<onevra:number-input v-model="volume" min="0" max="100" step="5" width="120" />
```

## slider

滑块。

| 属性 | 类型 | 说明 |
|------|------|------|
| `min` / `max` | float | 取值范围 |

- **v-model**：`float64`

```vue
<onevra:slider v-model="brightness" min="0" max="1" />
```

## rating

星级评分。

| 属性 | 类型 | 说明 |
|------|------|------|
| `max` | int | 星数（默认 5） |

- **v-model**：`int`

```vue
<onevra:rating v-model="score" max="5" />
```

## calendar / calendar-picker / time-picker

日历（内嵌面板）、日历选择器（弹出式）、时间选择器。三者均无专有属性。

- **v-model**：`time.Time`

```go
type VM struct {
    Date time.Time `mgv:"date"`
}
```

```vue
<onevra:calendar-picker v-model="date" />
<onevra:time-picker v-model="date" />
```

## color-picker / color-view

颜色选择器（可编辑）与颜色预览（只读）。均无专有属性。

- **v-model**：`ui.Color`

```go
type VM struct {
    Tint ui.Color `mgv:"tint"`
}
```

```vue
<onevra:color-picker v-model="tint" />
<onevra:color-view v-model="tint" />
```
