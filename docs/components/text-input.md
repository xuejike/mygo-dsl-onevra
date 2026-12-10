# 文本输入

## text-box

文本输入框，支持多行与只读。

| 属性 | 类型 | 说明 |
|------|------|------|
| `multiline` | bool | 多行模式 |
| `read-only` | bool | 只读 |
| + [通用布局属性](/guide/conventions#通用布局属性) | | |

- **v-model**：`string`
- **事件**：`@change`（内容变化）、`@submit`（回车提交）

```vue
<onevra:text-box v-model="query" @submit="search" />
<onevra:text-box v-model="notes" multiline height="120" />
```

## tag-input

标签输入：回车把输入片段固化为标签。

- + 通用布局属性
- **v-model**：`[]string`（标签数组）
- **事件**：`@change`（声明可用）

```go
type VM struct {
    Tags []string `mgv:"tags"`
}
```

```vue
<onevra:tag-input v-model="tags" />
```

## text

文本显示。子节点文本（含 `{{ 插值 }}`）即内容。

- + 通用布局属性
- 未声明的属性透传给底层元素链式方法（如 `font-size="18"`、`bold`）

```vue
<onevra:text font-size="18">当前音量：{{ volume }}</onevra:text>
```

## rich-text

富文本：由 `ui.Span` 数组渲染混合样式文本。

| 属性 | 类型 | 说明 |
|------|------|------|
| `spans` | list | **仅动态绑定**：`:spans="richSpans"`，Go 侧为 `[]ui.Span` |
| + 通用布局属性 | | |

```go
func (vm *VM) RichSpans() []ui.Span {
    return []ui.Span{
        {Text: "正文 "},
        {Text: "强调", Color: ui.Hex("#718eac")},
    }
}
```

```vue
<onevra:rich-text :spans="richSpans" />
```
