# 布局

## accordion

手风琴：多个可展开项，同时只展开一个。

- **槽子节点**：`<accordion-item>`，`label` 属性为标题，子树为展开内容

```vue
<onevra:accordion>
  <accordion-item label="基本信息">
    <onevra:text>名称、图标、版本</onevra:text>
  </accordion-item>
  <accordion-item label="高级">
    <onevra:text>调试与实验特性</onevra:text>
  </accordion-item>
</onevra:accordion>
```

## collapsible

可折叠面板。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 标题（点击切换折叠） |
| `arrow-position` | string | 箭头位置：`left` / `right`（默认） |

- **v-model**：`bool`（展开状态）
- **容器**：子节点为折叠内容

```vue
<onevra:collapsible v-model="showAdvanced" label="高级选项">
  <column gap="8" padding="8">
    <onevra:switch v-model="debug" label="调试日志" />
  </column>
</onevra:collapsible>
```

## split

分割面板：两个面板 + 可拖拽分隔线。

| 属性 | 类型 | 说明 |
|------|------|------|
| `vertical` | bool | 上下分割（默认左右） |
| `first-min` | float | 第一面板最小尺寸（DIP） |
| `second-min` | float | 第二面板最小尺寸（DIP） |

- **v-model**：`float64`（第一面板尺寸，DIP；拖拽后回写）
- **槽子节点**：`<first>` / `<second>`（两个面板内容）

```vue
<onevra:split v-model="sidebarWidth" first-min="160" second-min="240" fill>
  <first>
    <onevra:sidebar>…</onevra:sidebar>
  </first>
  <second>
    <onevra:scroll-view fill>…</onevra:scroll-view>
  </second>
</onevra:split>
```

## scroll-view

滚动视图。

| 属性 | 类型 | 说明 |
|------|------|------|
| `axes` | string | `vertical`（默认）/ `horizontal` / `both` |

- **容器**：子节点为滚动内容

```vue
<onevra:scroll-view axes="vertical" fill>
  <column gap="8" padding="12">…</column>
</onevra:scroll-view>
```

## scroll-edge-bar

滚动边缘栏：滚动到边缘时出现毛玻璃工具条。

| 属性 | 类型 | 说明 |
|------|------|------|
| `style` | string | `glass`（默认）/ `soft` |
| `bottom` | bool | 置底（默认置顶） |
| `height` | float | 高度 |
| `inset` | float | 边缘内缩 |

- **容器**：子节点为栏内容

```vue
<onevra:scroll-view fill>
  <onevra:scroll-edge-bar bottom>
    <row gap="8" padding="8">
      <onevra:button label="全选" variant="ghost" @click="selectAll" />
    </row>
  </onevra:scroll-edge-bar>
  <column>…长内容…</column>
</onevra:scroll-view>
```
