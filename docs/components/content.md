# 内容

## avatar

头像（姓名缩写 + 可选图片 + 在线状态）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `name` | string | 姓名（生成缩写与提示） |
| `size` | float | 直径（DIP） |
| `status` | string | `online` / `offline`，缺省不显示状态点 |

```vue
<onevra:avatar name="张三" size="36" status="online" />
```

## image

图像。

| 属性 | 类型 | 说明 |
|------|------|------|
| `src` | string | 资源路径（静态资源由 mygo-dsl 资源管线解析） |
| `alt` | string | 替代文本 |

::: warning 当前限制
现阶段渲染为占位（图像源接入在后续版本完善）；尺寸可用通用布局属性控制。
:::

## image-compare

图像对比：拖动分隔线比较前后两个槽的内容。

| 属性 | 类型 | 说明 |
|------|------|------|
| `orientation` | string | `horizontal`（默认）/ `vertical` |
| `before-label` / `after-label` | string | 两侧标签 |

- **v-model**：`float64`（分隔位置 0~100，缺省 50）
- **槽子节点**：`<before>` / `<after>`

```vue
<onevra:image-compare v-model="comparePos" before-label="修改前" after-label="修改后" height="300">
  <before><onevra:text>Before</onevra:text></before>
  <after><onevra:text>After</onevra:text></after>
</onevra:image-compare>
```

## file-icon

文件类型图标（按文件名/扩展名匹配图标）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `name` | string | 文件名或扩展名，如 `report.pdf` |

```vue
<onevra:file-icon name="archive.zip" />
```

## icon

图标（命名图标或 SVG 资源）。继承文本颜色和字体大小。

| 属性 | 类型 | 说明 |
|------|------|------|
| `name` | string | 图标名称（如 `lucide.Search`） |
| `size` | float | 尺寸（DIP），缺省继承字体大小 |
| `label` | string | 可访问标签 |

```vue
<onevra:icon name="lucide.Search" size="24" label="搜索" />
```

## list

虚拟列表：按 `count` 逐项构建，子节点在每项上下文中渲染，可用作用域变量 `i`（行号）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `count` | int | 行数 |

- **容器**：子节点为行模板

```vue
<onevra:list :count="rows">
  <row padding="6">
    <onevra:text>第 {{ i + 1 }} 行</onevra:text>
  </row>
</onevra:list>
```

## grid-view

网格视图：与 list 类似，按 `count` 构建单元格，作用域变量 `i`。

| 属性 | 类型 | 说明 |
|------|------|------|
| `count` | int | 单元格数 |
| `min-width` | float | 单元格最小宽度（默认 100） |
| `height` | float | 单元格高度（默认 100） |

```vue
<onevra:grid-view :count="photos.length" min-width="120" height="120">
  <onevra:avatar :name="photos[i]" />
</onevra:grid-view>
```

## tree / tree-item

树：`tree` 为容器，`tree-item` 为节点（可嵌套子节点）。

**tree-item**：

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 节点文字 |
| `selected` | bool | 选中态 |

- **v-model**：`bool`（展开/收起）

```vue
<onevra:tree>
  <onevra:tree-item v-model="srcOpen" label="src">
    <onevra:tree-item label="main.go" />
    <onevra:tree-item label="util.go" />
  </onevra:tree-item>
  <onevra:tree-item label="README.md" />
</onevra:tree>
```

## tree-virtualized

虚拟化树：适用于大数据量树形结构。使用 `<node>` 子节点声明节点，通过 `parent` 属性组装层级。

| 属性 | 类型 | 说明 |
|------|------|------|
| `height` | float | 容器高度（DIP），缺省自适应 |

- **槽子节点**：`<node>` 声明节点

**node** 属性：

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 节点文字 |
| `parent` | string | 父节点 ID（缺省为根节点） |

```vue
<onevra:tree-virtualized height="400">
  <node label="src">
    <node label="main.go" />
    <node label="util.go" />
  </node>
  <node label="README.md" />
</onevra:tree-virtualized>
```

## table

表格：`columns` 声明表头，子节点渲染单元格内容。

| 属性 | 类型 | 说明 |
|------|------|------|
| `columns` | string[] | 列标题：`:columns="['名称','大小','修改时间']"` |

```vue
<onevra:table :columns="['名称', '大小']">
  <!-- 单元格内容 -->
</onevra:table>
```

## table-virtualized

虚拟化表格：大数据量按可视区构建。子节点在单元格上下文中渲染，作用域变量 `row` / `col`。

| 属性 | 类型 | 说明 |
|------|------|------|
| `columns` | string[] | 列标题 |
| `count` | int | 行数 |

```vue
<onevra:table-virtualized :columns="['ID', '名称']" :count="10000">
  <onevra:text>{{ row }}-{{ col }}</onevra:text>
</onevra:table-virtualized>
```
