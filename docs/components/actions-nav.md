# 操作与导航

## button

onevra 按钮。子节点文本或 `label` 属性为按钮文字。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 按钮文字 |
| `variant` | string | `primary`（默认）/ `outline` / `secondary` / `ghost` |
| + [通用布局属性](/guide/conventions#通用布局属性) | | |

- **事件**：`@click`

```vue
<onevra:button label="保存" variant="primary" @click="save" />
<onevra:button variant="ghost" @click="cancel">取消</onevra:button>
```

## icon-button

图标按钮。`icon` 为命名图标（lucide 图标名）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `icon` | string | 命名图标名，如 `settings` |
| `label` | string | 可访问名称 |
| `style` | string | `plain`（默认）/ `toolbar` / `compact` |
| + 通用布局属性 | | |

- **事件**：`@click`

```vue
<onevra:icon-button icon="settings" label="设置" @click="openSettings" />
```

## toggle-button

切换按钮（按下保持选中态）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 按钮文字 |
| + 通用布局属性 | | |

- **v-model**：`bool`（选中态）
- **事件**：`@change`

```vue
<onevra:toggle-button v-model="bold" label="加粗" @change="applyStyle" />
```

## hold-to-confirm

长按确认按钮，用于危险操作防误触。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 按钮文字 |
| + 通用布局属性 | | |

- **v-model**：`bool`（长按确认后变为 true；建议配合 `On<字段>Changed()` 回调执行动作）

```vue
<onevra:hold-to-confirm v-model="confirmed" label="长按删除" />
```

```go
// 长按完成后字段变为 true，帧末自动回调
func (vm *VM) OnConfirmedChanged() {
    if vm.Confirmed { vm.Remove() }
}
```

## menu

菜单按钮：点击弹出菜单。子节点 `<menu-item>` / `<menu-separator>` 按声明顺序排列。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 按钮文字 |
| `variant` | string | `primary` / `outline` / `secondary` / `ghost` |
| + 通用布局属性 | | |

- **事件**：`@select`，携带菜单项文本
- **槽子节点**：
  - `<menu-item>`：文本即菜单项；属性 `disabled`
  - `<menu-separator>`：分隔线

```vue
<onevra:menu label="文件" @select="onMenuSelect">
  <menu-item>新建</menu-item>
  <menu-item>打开</menu-item>
  <menu-separator />
  <menu-item disabled>导出（不可用）</menu-item>
</onevra:menu>
```

```go
func (vm *VM) OnMenuSelect(text string) { /* "新建" */ }
```

## context-menu

右键菜单：`<anchor>` 槽为触发区域，右键弹出菜单。

- **事件**：`@select`，携带菜单项文本
- **槽子节点**：`<anchor>`（触发区域）、`<menu-item>`、`<menu-separator>`
- + 通用布局属性

```vue
<onevra:context-menu @select="onContextAction">
  <anchor>
    <onevra:text>在这块区域点右键</onevra:text>
  </anchor>
  <menu-item>复制</menu-item>
  <menu-item>粘贴</menu-item>
</onevra:context-menu>
```

## tabs

标签页。标签来自 `labels` 属性或 `<tab>` 子节点文本。

| 属性 | 类型 | 说明 |
|------|------|------|
| `labels` | string[] | 标签文字数组：`:labels="['通用','声音']"` |
| `variant` | string | `underline`（默认）/ `segmented` |
| `segmented` | bool | 等同 `variant="segmented"` |
| `underline` | bool | 等同 `variant="underline"` |

- **v-model**：`int`（当前标签索引）
- **槽子节点**：`<tab>`（无 `labels` 时取各 `<tab>` 文本为标签）

```vue
<onevra:tabs v-model="tab" :labels="['通用', '声音', '关于']" segmented />
<column v-if="tab == 0">…通用页…</column>
```

## breadcrumbs

面包屑导航。

| 属性 | 类型 | 说明 |
|------|------|------|
| `items` | string[] | 层级文字：`:items="['根','文档','当前']"` |
| + 通用布局属性 | | |

- **v-model**：`int`（选中层级索引）
- **事件**：`@choose`（声明可用）

```vue
<onevra:breadcrumbs :items="['首页', '文档', '详情页']" v-model="crumb" />
```

## sidebar / sidebar-item / sidebar-section

侧边栏三件套：容器、可点击项、分组。

**sidebar**（容器）：+ 通用布局属性，子节点为 sidebar 内容。

**sidebar-item**：

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 项文字 |
| `icon` | string | 命名图标名 |
| `selected` | bool | 是否选中态 |
| + 通用布局属性 | | |

- **事件**：`@click`

**sidebar-section**：

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 分组标题 |
| + 通用布局属性 | | |

```vue
<onevra:sidebar width="220" fill>
  <onevra:sidebar-section label="工作区">
    <onevra:sidebar-item label="收件箱" icon="inbox" :selected="page == 'inbox'" @click="go('inbox')" />
    <onevra:sidebar-item label="已发送" icon="send" :selected="page == 'sent'" @click="go('sent')" />
  </onevra:sidebar-section>
</onevra:sidebar>
```
