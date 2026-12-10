# 数据可视化

四个数据组件（`chart` / `relation-graph` / `tree-graph` / `flow-graph`）都用[槽子节点](/guide/slot-children)声明数据，交互状态由组件内部保留（跨帧记忆布局、缩放、悬停）。

## chart

图表。`type` 决定图型与数据槽：

| type | 图型 | 数据槽 |
|------|------|--------|
| `bar`（默认） | 分组柱状图（零基线，含负值） | `<series>` |
| `line` | 单调折线（缺失值断线） | `<series>` |
| `area` | 半透明面积图 | `<series>` |
| `stacked-bar` | 堆叠柱状图（正负分别堆叠） | `<series>` |
| `donut` | 环形图 | `<slice>` |
| `bubble` | 气泡打包图 | `<slice>` |
| `split-bar` | 占比条 | `<slice>` |

### 属性

| 属性 | 类型 | 说明 |
|------|------|------|
| `type` | string | 图型（见上表） |
| `labels` | string[] | 直角坐标图的类目轴：`:labels="['一','二','三']"` |
| `plot-height` | float | 绘图区高度（DIP，默认 220；图例另计） |
| `hide-legend` | bool | 隐藏图例 |
| `label` | string | 可访问名称 |
| `description` | string | 可访问描述 |
| `empty-text` | string | 空数据占位文字（默认 `—`） |

### `<series>`（直角坐标图）

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 系列 ID（图例隐藏状态的键） |
| `label` | string | 系列名（图例文字） |
| `values` | float[] | 与 `labels` 对齐的数值：`:values="[3,5,4]"` 或 `values="3 5 4"`；缺失/非有限值为断点 |
| `color` | color | 系列颜色（缺省按序取柔和配色） |

### `<slice>`（donut / bubble / split-bar）

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 切片 ID |
| `label` | string | 切片名 |
| `value` | float | 数值（只有正的有限值占比） |
| `color` | color | 切片颜色 |

### 示例

```vue
<onevra:chart type="bar" :labels="['一月', '二月', '三月']" plot-height="240">
  <series id="income" label="收入" :values="[320, 402, 391]" />
  <series id="cost" label="支出" :values="[220, 282, 251]" color="#b09b67" />
</onevra:chart>

<onevra:chart type="donut">
  <slice id="desktop" label="桌面" value="52" />
  <slice id="mobile" label="移动" value="48" color="#718eac" />
</onevra:chart>
```

点击图例可隐藏/显示系列；悬停/键盘选择显示数值提示。数据变化带 300ms 数值过渡动画。

## relation-graph

力导向关系图：节点按分组聚拢着色，边为弹簧；拖拽平移、滚轮/捏合缩放、拖动节点、悬停高亮邻域。

### 属性

| 属性 | 类型 | 说明 |
|------|------|------|
| `height` | float | 固定高度；**缺省填满父容器**（父容器须有界） |
| `label` | string | 可访问描述（默认报告节点/边数量） |
| `empty-text` | string | 无节点时的占位文字 |
| `hover-depth` | int | 悬停节点时保持高亮的边数（默认 1） |

- **事件**：`@open`（双击 `openable` 节点，携带节点 ID）

### `<node>`

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 节点 ID（必填且唯一，边靠它引用） |
| `label` | string | 节点文字（缺省用 ID） |
| `group` | string | 分组名（同组聚拢、同色） |
| `weight` | float | 权重（决定节点大小；缺省用边数） |
| `size` | float | 直接指定直径（优先于 weight） |
| `color` / `label-color` | color | 覆盖分组配色 |
| `openable` | bool | 可双击打开（绑定了 `@open` 时默认全部可打开） |

### `<edge>`

| 属性 | 类型 | 说明 |
|------|------|------|
| `source` / `target` | string | 两端节点 ID（未知 ID / 自环被忽略） |
| `width` | float | 线宽（默认 1） |
| `color` | color | 线色（缺省用源节点颜色） |
| `distance` | float | 弹簧静止长度（缺省用全局链接距离） |

### 示例

```vue
<onevra:relation-graph height="320" @open="openNode">
  <node id="go" label="Go" group="lang" />
  <node id="mygo" label="mygo" group="ui" />
  <node id="onevra" label="onevra" group="ui" />
  <edge source="mygo" target="go" />
  <edge source="onevra" target="mygo" width="2" />
</onevra:relation-graph>
```

## tree-graph

矩形树图：层级值以嵌套矩形呈现（面积即占比），点击下钻、面包屑返回、悬停显示路径/占比提示。适合磁盘占用、预算分解。

### 属性

| 属性 | 类型 | 说明 |
|------|------|------|
| `height` | float | 固定高度；缺省填满父容器 |
| `label` | string | 图表名（也是面包屑首项） |
| `description` | string | 可访问描述 |
| `hide-header` | bool | 隐藏面包屑与总计 |
| `measure-label` | string | 第二度量名（设置后叶子按 `measure` 着色，如「增长率」） |
| `empty-text` | string | 无正值数据时占位文字 |

- **事件**：`@open`（打开叶子节点，携带 ID）

### `<node>`

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 节点 ID（必填且唯一） |
| `parent` | string | 父节点 ID（缺省为根；悬空引用按根处理） |
| `label` | string | 显示名 |
| `value` | float | 叶子的大小；分支取子节点合计（value 更大时用 value，差额留白） |
| `caption` | string | 大叶子在数值下方显示的次要文字 |
| `measure` | float | 第二度量（配合 `measure-label` 着色） |
| `color` | color | 着色该节点及其后代 |

### 示例

```vue
<onevra:tree-graph height="300" label="磁盘占用" measure-label="增长" @open="openFile">
  <node id="root" label="项目" />
  <node id="src" parent="root" label="src" />
  <node id="a" parent="src" label="app.go" value="120" measure="3" caption="120 MB" />
  <node id="b" parent="src" label="util.go" value="40" measure="-1" />
  <node id="assets" parent="root" label="assets" value="300" />
</onevra:tree-graph>
```

## flow-graph

流程图：有向图自动布局——节点按边的方向分层、层内排序减少交叉、边为正交折线。拖拽平移、滚轮缩放、键盘可达。

### 属性

| 属性 | 类型 | 说明 |
|------|------|------|
| `direction` | string | `top-to-bottom`（默认）/ `left-to-right`（或 `ltr`） |
| `height` | float | 固定高度；缺省填满父容器 |
| `node-gap` | float | 同层节点间距（默认 40） |
| `rank-gap` | float | 层间距（默认 72） |
| `label` | string | 可访问描述 |
| `empty-text` | string | 无节点时占位文字 |

- **v-model**：`string`（选中节点 ID，双向）
- **事件**：`@select`（单击节点/空白，携带 ID，空白为 `""`）、`@open`（双击节点，携带 ID）

### `<node>`

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 节点 ID（必填且唯一） |
| `label` | string | 可访问名称，也是默认卡片标题 |
| `description` | string | 默认卡片副标题 |
| `width` / `height` | float | 固定节点尺寸（缺省按内容测量） |
| `muted` | bool | 淡化（跳过的步骤） |

**子树**存在时作为节点内容（自定义卡片）；否则渲染默认卡片（label + description）。

### `<edge>`

| 属性 | 类型 | 说明 |
|------|------|------|
| `source` / `target` | string | 两端节点 ID |
| `label` | string | 线上的文字 |
| `dashed` | bool | 虚线 |
| `color` | color | 线色（缺省用主题柔和线色） |
| `width` | float | 线宽（默认 1.5） |

### 示例

```vue
<onevra:flow-graph v-model="selected" height="320" direction="left-to-right"
                   @select="onSelect" @open="openNode">
  <node id="fetch" label="拉取数据" description="每日 02:00" />
  <node id="clean" label="清洗" />
  <node id="load" label="入库" />
  <node id="notify" label="通知" muted />
  <edge source="fetch" target="clean" label="原始表" />
  <edge source="clean" target="load" />
  <edge source="load" target="notify" dashed label="失败时" />
</onevra:flow-graph>
```
