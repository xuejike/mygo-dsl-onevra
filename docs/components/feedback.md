# 反馈与浮层

## badge

徽章（状态小标签）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `text` | string | 徽章文字 |
| `variant` | string | 色调：`success` / `warning` / `danger` / `accent`，缺省为中性 |

```vue
<onevra:badge text="进行中" variant="accent" />
<onevra:badge :text="count + ' 条新消息'" variant="warning" />
```

## dialog

模态对话框。子节点为对话框面板内容。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 可访问名称 |

- **v-model**：`bool`（开合状态，双向：置 true 打开，用户关闭时写回 false）

```vue
<onevra:dialog v-model="showDialog" label="重命名">
  <column padding="16" gap="12">
    <onevra:text-box v-model="newName" />
    <onevra:button label="确定" @click="rename" />
  </column>
</onevra:dialog>
```

## alert-dialog

确认/取消警告对话框。

| 属性 | 类型 | 说明 |
|------|------|------|
| `title` | string | 标题 |
| `message` | string | 正文 |
| `confirm` | string | 确认按钮文字（默认「确定」） |
| `cancel` | string | 取消按钮文字（默认「取消」） |

- **v-model**：`bool`（开合状态；用户做出选择后自动置 false）
- **事件**：`@confirm`（点击确认）、`@cancel`（点击取消或 Esc/点击遮罩关闭）

```vue
<onevra:alert-dialog v-model="confirmDelete" title="删除" message="确定删除该项目？"
  confirm="删除" cancel="取消" @confirm="doDelete" @cancel="onCancel" />
```

## popover

弹出框：`<anchor>` 槽为触发元素，子节点为弹层内容。

- **v-model**：`bool`（开合状态）
- **槽子节点**：`<anchor>`（必填，弹层锚定的触发区域）

```vue
<onevra:popover v-model="menuOpen">
  <anchor>
    <onevra:button label="更多" @click="toggleMenu" />
  </anchor>
  <column padding="8" gap="4">
    <onevra:button label="编辑" variant="ghost" @click="edit" />
    <onevra:button label="删除" variant="ghost" @click="remove" />
  </column>
</onevra:popover>
```

## tooltip

工具提示：悬停 `<anchor>` 槽内容时显示文字。

| 属性 | 类型 | 说明 |
|------|------|------|
| `text` | string | 提示文字 |

- **槽子节点**：`<anchor>`（必填）

```vue
<onevra:tooltip text="刷新列表">
  <anchor>
    <onevra:icon-button icon="refresh" label="刷新" @click="reload" />
  </anchor>
</onevra:tooltip>
```

## toasts

消息提示宿主：占位元素，实际 toast 由 Go 侧调用 onevra 的 Toast API 弹出，本组件决定弹出位置。

| 属性 | 类型 | 说明 |
|------|------|------|
| `position` | string | `top` / `bottom` / `top-start` / `top-end` / `bottom-start` / `bottom-end` |

```vue
<onevra:toasts position="bottom-end" />
```

## progress / progress-ring

进度条 / 进度环。

| 属性 | 类型 | 说明 |
|------|------|------|
| `value` | float | 进度 0~1 |

```vue
<onevra:progress :value="percent / 100" />
<onevra:progress-ring :value="percent / 100" />
```

## skeleton

骨架屏（加载占位）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `lines` | int | 文本行数 |
| `avatar` | bool | 显示头像占位 |
| `label` | string | 可访问名称 |

```vue
<onevra:skeleton v-if="loading" :lines="3" avatar />
```

## spinner

加载动画。

| 属性 | 类型 | 说明 |
|------|------|------|
| `variant` | string | `ring`（默认）/ `spokes` |

```vue
<onevra:spinner variant="spokes" />
```

## stepper

步骤条。

| 属性 | 类型 | 说明 |
|------|------|------|
| `steps` | string[] | 步骤名：`:steps="['填写','确认','完成']"` |
| `current` | int | 当前步骤索引 |
| `vertical` | bool | 纵向排列 |

```vue
<onevra:stepper :steps="['填写', '确认', '完成']" :current="step" />
```
