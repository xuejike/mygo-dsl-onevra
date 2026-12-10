# 槽子节点

进阶组件用**槽子节点**声明结构化数据：父组件 Spec 声明槽标签（如 `chart` 的 `<series>`），子节点的属性、文本与子树由父组件在渲染期读取组装。槽标签无需注册，属性也不做组件级校验。

## 通用规则

所有 onevra 进阶组件的槽子节点遵循同一套解析约定：

### 1. 条目 ID

数据类条目（蜂窝单元、卡片、图表系列、图节点、命令等）都需要稳定且唯一的 ID，按以下优先级解析：

1. `id` 属性：`<node id="start" ... />`
2. 子节点文本内容：`<card>里斯本</card>` → ID 为 `里斯本`
3. 自动回退：`<槽标签>-<序号>`（如 `node-1`、`item-2`），按声明顺序从 1 计数

```html
<onevra:flow-graph>
  <node id="start" label="开始" />   <!-- ID = start -->
  <node label="处理" />              <!-- ID = node-2（无文本，回退生成） -->
  <edge source="start" target="node-2" />
</onevra:flow-graph>
```

::: warning 建议
只要条目之间存在引用（edge 的 source/target、tree-graph 的 parent），**务必显式写 `id`**，不要依赖自动回退。
:::

### 2. 静态属性是字符串

槽子节点不是注册组件，静态属性不做类型转换，一律以字符串到达；动态属性（`:attr="expr"`）则是求值后的 Go 值。onevra 的解析对两种形式都宽容：

| 写法 | 到达值 | 解析结果 |
| --- | --- | --- |
| `value="52"` | 字符串 `"52"` | 52.0 |
| `:value="item.count"` | float64 | 原值 |
| `values="3 5 4"` | 字符串 | `[3, 5, 4]`（逗号或空白分隔） |
| `:values="[3, 5, 4]"` | []any | `[3, 5, 4]` |
| `disabled` | 空字符串 | true（无值属性） |
| `disabled="false"` | 字符串 | false |
| `color="#718eac"` | 字符串 | ui.Color（#hex） |
| `:color="theme.accent"` | ui.Color | 原值 |

### 3. 子树 = 自定义内容

带元素子节点的槽子节点，其子树在父组件预留的位置渲染（如 settings 行的控件、flow-graph 节点卡片、carousel 幻灯片内容）；仅有属性/文本时，父组件渲染默认外观（如默认卡片、默认圆形单元）。

```html
<!-- 默认外观：卡片显示 label -->
<onevra:card-stack>
  <card label="里斯本" />
</onevra:card-stack>

<!-- 自定义卡面：子树填充卡片 -->
<onevra:card-stack>
  <card label="里斯本">
    <column padding="16" gap="8" fill>
      <onevra:text>里斯本</onevra:text>
      <onevra:progress value="0.7" />
    </column>
  </card>
</onevra:card-stack>
```

### 4. 声明顺序有意义

- `floating-button-group`：`<button>` 与 `<separator>` 按文档顺序排列；
- `settings`：分类、分组按首次出现顺序排列，同 ID 自动合并；
- `tree-graph`：`parent` 可指向任意已声明节点（顺序无关），悬空引用按根节点处理。

### 5. v-for 生成条目

槽子节点支持 `v-for`，配合动态属性可以由数据驱动：

```html
<onevra:chart type="bar" :labels="months">
  <series v-for="s in seriesList" :key="s.id" :id="s.id" :label="s.name" :values="s.values" />
</onevra:chart>
```

## 支持的组件

| 组件 | 槽标签 | 用途 |
| --- | --- | --- |
| [settings](/components/settings) | `item` | 设置项（分类/分组/标题/控件子树） |
| [honeycomb](/components/showcase#honeycomb) | `item` | 蜂窝单元 |
| [card-stack](/components/showcase#card-stack) | `card` | 卡片 |
| [carousel](/components/showcase#carousel) | `slide` | 幻灯片 |
| [floating-button-group](/components/showcase#floating-button-group) | `button` `separator` | 工具条按钮 |
| [avatar-group](/components/showcase#avatar-group) | `member` | 成员头像 |
| [chart](/components/datavis#chart) | `series` `slice` | 数据系列 / 分类切片 |
| [relation-graph](/components/datavis#relation-graph) | `node` `edge` | 图节点 / 边 |
| [tree-graph](/components/datavis#tree-graph) | `node` | 树图节点（parent 组层级） |
| [flow-graph](/components/datavis#flow-graph) | `node` `edge` | 流程节点 / 边 |
| [command-palette](/components/interactive#command-palette) | `item` | 命令条目 |
| menu / context-menu | `menu-item` `menu-separator` | 菜单项 |
| tabs | `tab` | 标签页 |
| split | `first` `second` | 左右/上下面板 |
| image-compare | `before` `after` | 对比两侧 |
| accordion | `accordion-item` | 手风琴项 |
