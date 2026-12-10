# 展示组件

这批组件多为「有界父容器 + 数据驱动」的展示型控件，数据用[槽子节点](/guide/slot-children)声明。

## honeycomb

蜂窝布局：像表盘一样把条目铺在可拖拽/缩放的蜂窝球面上，中心项戴高亮环与标题。适合联系人、应用、媒体库。

| 属性 | 类型 | 说明 |
|------|------|------|
| `curvature` | float | 球面曲率，0=1；负值摊平（同尺寸平铺），最大 2 |
| `gap` | float | 相邻单元间距（DIP，默认 10，最大 56） |
| `offset-y` | float | 垂直偏移（负值上移，为底部输入区让位） |
| `selected-label` | string | 选中项的可访问名称 |

- **v-model**：`string`（选中项 ID）
- **事件**：`@choose`（用户选中，携带 ID）、`@press`（按下）
- **槽子节点**：`<item>`
  - `id` / 文本：条目 ID
  - `label`：可访问名称（缺省用 ID）
  - `caption`：居中时显示在下方的小标题
  - `ring`：高亮环颜色（`#hex`，缺省用主题强调色）
  - 子树：单元格内容（缺省渲染带 label 的圆形）

```vue
<onevra:honeycomb v-model="selected" @choose="onPick" gap="12">
  <item id="alice" label="Alice" caption="在线" ring="#718eac" />
  <item id="bob" label="Bob" />
  <item id="carol" label="Carol" />
</onevra:honeycomb>
```

::: tip
需放在**有界高度**的父容器中；`selected` 未匹配任何项时自动回退到第一项。
:::

## card-stack

卡片堆叠：顶部卡片可左右拖拽/甩出做出决策，配「跳过/保留」按钮与撤销、重置。适合匹配、分拣、审阅。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 可访问名称（默认「Cards」） |
| `left-label` / `right-label` | string | 左/右动作按钮文字（默认「Pass」/「Keep」） |
| `left-outcome` / `right-outcome` | string | 决策的过去式措辞（用于无障碍播报，如「已跳过」） |

- **事件**：`@decide`（携带 `id` 与 `"left"`/`"right"`）、`@undo`（撤回，携带 id）、`@reset`（全部撤回）
- **槽子节点**：`<card>`（`id` / 文本为 ID，`label` 为可访问名，子树为卡面；缺省渲染带 label 的卡面）

```vue
<onevra:card-stack left-label="跳过" right-label="保留" @decide="onDecide">
  <card id="lisbon" label="里斯本" />
  <card id="porto" label="波尔图">
    <column padding="16" gap="8" fill>
      <onevra:text font-size="20">波尔图</onevra:text>
      <onevra:text color="text-muted">葡萄牙第二大城市</onevra:text>
    </column>
  </card>
</onevra:card-stack>
```

```go
func (vm *VM) OnDecide(id, decision string) {
    fmt.Println(id, decision) // lisbon right
}
```

## carousel

轮播：居中的幻灯片，两侧邻页缩小淡出；下方指示器 + 前后箭头，可选自动播放。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 可访问名称 |
| `slide-width` | float | 单页最大宽度（DIP，默认 340；最多占轮播宽度 80%） |
| `interval` | float | 自动播放间隔（**秒**，>0 时显示播放控件） |

- **v-model**：`int`（当前页索引，双向）
- **事件**：`@change`（用户翻页，携带索引）
- **槽子节点**：`<slide>`（每个 `<slide>` 的子树为一页）

```vue
<onevra:carousel v-model="page" label="精选" interval="4" @change="onPage">
  <slide><onevra:text>第一页</onevra:text></slide>
  <slide><onevra:text>第二页</onevra:text></slide>
  <slide><onevra:text>第三页</onevra:text></slide>
</onevra:carousel>
```

## floating-button-group

浮动按钮组：柔和按钮排成工具条，共享一个在按钮间弹性滑动的高亮。用于动作集合（非持久选择——那应该用 tabs / toggle）。

| 属性 | 类型 | 说明 |
|------|------|------|
| `label` | string | 工具条可访问名称 |
| `variant` | string | `muted`（默认，安静贴在面板上）/ `raised`（浮起带阴影，适合覆盖在内容上） |
| `orientation` | string | `horizontal`（默认）/ `vertical` |

- **事件**：`@click`（携带被点按钮的 ID）
- **槽子节点**（按声明顺序，用 `OrderedChildren`）：
  - `<button>`：`id` / `label`（文本）、`icon`（命名图标）、`icon-only`、`disabled`、`toggle`+`on`（切换态）、`shortcut`（提示，不绑定按键）
  - `<separator>`：分隔线

```vue
<onevra:floating-button-group label="编辑工具" variant="raised" @click="onTool">
  <button id="copy" label="复制" icon="copy" shortcut="⌘C" />
  <button id="paste" label="粘贴" icon="clipboard" />
  <separator />
  <button id="present" label="演示" toggle :on="presenting" />
</onevra:floating-button-group>
```

## avatar-group

头像组：重叠排列的成员头像，超出 `max` 的折叠为「+N」芯片，悬停时松散展开。

| 属性 | 类型 | 说明 |
|------|------|------|
| `max` | int | 折叠前最多显示几个（默认 4；负值全部折叠） |
| `size` | float | 头像直径（DIP，缺省用标准尺寸） |
| `overlap` | float | 每个头像覆盖前一个的距离（DIP，缺省直径 1/6；负值改为留间距） |
| `reverse` | bool | 首个成员在最前（后面的藏在其后） |
| `label` | string | 可访问名称（默认「Team members」） |

- **槽子节点**：`<member>`（`name` / 文本为姓名，`status`：`online`/`offline`）

```vue
<onevra:avatar-group max="3" size="32" label="协作成员">
  <member name="张三" status="online" />
  <member name="李四" />
  <member name="王五" status="offline" />
  <member name="赵六" />
</onevra:avatar-group>
```

## pixel-grid

像素网格背景容器：主题化的非交互方格线背景，子节点渲染在网格之上并裁剪到边界。适合画布、编辑器底板。

| 属性 | 类型 | 说明 |
|------|------|------|
| `spacing` | float | 网格间距（DIP，默认 16，最小 4） |
| `major-every` | int | 每第 n 条线加粗（默认 8；负值关闭加粗） |
| + [通用布局属性](/guide/conventions#通用布局属性) | | 用 `width`/`height`/`fill` 设定尺寸 |

- **容器**：子节点渲染在网格上方

```vue
<onevra:pixel-grid spacing="16" major-every="4" fill background="surface">
  <!-- 画布内容 -->
</onevra:pixel-grid>
```
