# 交互与背景

## command-palette

命令面板：搜索框 + 分组结果列表，内置模糊过滤（标题/关键词，多词与匹配）。两种呈现方式：内嵌视图（面板/侧栏）或模态对话框。

### 属性

| 属性 | 类型 | 说明 |
|------|------|------|
| `dialog` | bool | 以对话框呈现（配合 v-model 控制开合） |
| `dialog-label` | string | 对话框可访问名称 |
| `placeholder` | string | 搜索框占位文字 |
| `search-label` | string | 搜索框可访问名称 |
| `results-label` | string | 结果区可访问名称 |
| `empty-text` | string | 无匹配时文字 |
| `loading-text` | string | 加载中文字 |
| `expand-on-search` | bool | 有查询词才展开结果区 |
| `loading` | bool | 显示加载态（抑制激活） |
| `error` | string | 显示错误态（优先于 loading） |

- **v-model**：`bool`（仅 `dialog` 模式：对话框开合）
- **事件**：`@activate`（回车或单击命令，携带命令 ID）

### `<item>`

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 命令 ID（`@activate` 携带） |
| `title` | string | 命令名（缺省用 ID） |
| `description` | string | 次要说明 |
| `group` | string | 分组名（同组连续显示） |
| `shortcut` | string | 快捷键提示文字（仅展示，按键绑定用 mygo-dsl 的 `<shortcuts>`） |
| `keywords` | string[] | 附加搜索词 |
| `icon` | string | 命名图标 |
| `disabled` | bool | 禁用（不可激活） |

### 示例

```vue
<!-- 对话框模式：Cmd+K 打开 -->
<onevra:command-palette dialog v-model="paletteOpen" placeholder="输入命令…" @activate="runCommand">
  <item id="new" title="新建文件" group="文件" shortcut="⌘N" icon="file-plus" keywords="create,新建" />
  <item id="save" title="保存" group="文件" shortcut="⌘S" icon="save" />
  <item id="theme" title="切换主题" group="视图" icon="palette" />
  <item id="deploy" title="部署" group="危险" disabled />
</onevra:command-palette>
```

```go
func (vm *VM) RunCommand(id string) {
    switch id {
    case "new":  vm.NewFile()
    case "save": vm.Save()
    }
    vm.PaletteOpen = false // 宿主决定是否关闭
}
```

## conversation

对话视图：有界高度的滚动视口，新消息自动跟随到底部；用户上滚阅读时暂停跟随，右下角浮出「跳到最新」按钮。内容宽度自动约束为 720 DIP 阅读宽度。

| 属性 | 类型 | 说明 |
|------|------|------|
| `jump-label` | string | 跳转按钮提示文字（默认「跳到最新」） |

- **容器**：子节点为对话内容（消息气泡、卡片等），通常配合 `v-for` 渲染消息列表

```vue
<column fill>
  <onevra:conversation jump-label="回到最新" grow="1">
    <column v-for="(msg, i) in messages" :key="i" gap="8">
      <onevra:text color="text-muted">{{ msg.role }}</onevra:text>
      <onevra:text>{{ msg.text }}</onevra:text>
    </column>
  </onevra:conversation>
  <onevra:text-box v-model="draft" multiline @submit="send" />
</column>
```

::: tip
父容器必须有界高度（如 `fill` 的列）。onevra 的 `chat` 包还提供 Turn、Composer 等更完整的对话组件，可按需通过 [dsl.Register](https://xuejike.github.io/mygo-dsl/guide/custom-components) 自行注册。
:::

## gesture

手势容器：把滚轮与触控板输入分类为**平移**与**缩放**，事件直达 ViewModel；只观察输入、不拦截（子元素照常收到事件）。适合自定义画布、地图、图片查看器。

| 属性 | 类型 | 说明 |
|------|------|------|
| + [通用布局属性](/guide/conventions#通用布局属性) | | 用 `fill` / `width` / `height` 决定感应区域 |

- **事件**：
  - `@pan` → `(dx, dy float64)`：双指拖动（触控板）或横向滚轮
  - `@zoom` → `(scale float64)`：滚轮 / 捏合 / Ctrl+滚动，`scale` 为倍率（>1 放大）
- **容器**：子节点为被操作的内容

```vue
<onevra:gesture fill @pan="onPan" @zoom="onZoom">
  <!-- 画布内容按 viewX/viewX/zoom 变换渲染 -->
</onevra:gesture>
```

```go
func (vm *VM) OnPan(dx, dy float64) { vm.ViewX += dx; vm.ViewY += dy }
func (vm *VM) OnZoom(scale float64) { vm.Zoom *= scale }
```

分类规则：捏合 → 缩放；触控板双指 → 平移（按住 Ctrl/⌘ 时为缩放）；鼠标滚轮 → 缩放（横向滚轮或 macOS 上 Shift+滚轮 → 平移）。

## shader-background

着色器背景（信号点阵）：稀疏点阵随慢噪声呼吸，跟随指针聚光，点击处泛起涟漪。填满父容器，子节点渲染在其上。适合欢迎页、空态页。

| 属性 | 类型 | 说明 |
|------|------|------|
| `color` | color | 点阵静息色（缺省用主题弱化文字色） |
| `accent` | color | 指针/涟漪色（缺省用主题强调色） |
| `intensity` | float | 对比强度（默认 1，≤2 适合文字底） |
| `scale` | float | 点阵间距缩放（默认 1） |
| `still` | bool | 冻结漂移（保留指针反馈） |
| `inert` | bool | 完全忽略指针（无聚光无涟漪） |

- **容器**：子节点渲染在背景之上

```vue
<onevra:shader-background intensity="1.2">
  <column fill center gap="12">
    <onevra:text font-size="24">欢迎</onevra:text>
    <onevra:button label="开始" variant="primary" @click="start" />
  </column>
</onevra:shader-background>
```

::: warning 渲染器要求
着色器只在 **GPU 渲染器**下绘制；CPU 渲染器（含测试环境）自动退化为纯主题背景，不影响布局与功能。系统开启「减弱动态效果」时冻结漂移动画。
:::
