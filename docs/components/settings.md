# 设置页 settings

`settings` 把完整的设置界面（搜索、分类侧边栏、分组、设置项）声明为一组扁平的 `<item>` 子节点。组件内部自动组装分类/分组层级，提供全文搜索、窄布局（分类下拉 + 行内堆叠）与无侧边栏模式。

需放在**有界高度**的父容器中（自动填满）。

## 属性

| 属性 | 类型 | 说明 |
|------|------|------|
| `title` | string | 设置页标题（默认取 onevra 本地化文案） |
| `narrow` | bool | 窄布局：侧边栏换成分类下拉，控件移到文字下方 |
| `hide-search` | bool | 隐藏搜索框 |
| `hide-sidebar` | bool | 隐藏分类导航，所有分类平铺在一页 |
| `search-placeholder` | string | 搜索框占位文字 |
| `close-label` | string | 关闭按钮的可访问名称 |

- **v-model**：`string`（当前分类 ID，双向：外部可设置初始分类，用户切换分类时回写）
- **事件**：`@close`（点击标题栏关闭按钮时触发；绑定后才会显示关闭按钮）

## `<item>` 槽子节点

每个 `<item>` 声明一个设置项，通过属性挂到分类与分组：

| 属性 | 类型 | 说明 |
|------|------|------|
| `id` | string | 设置项 ID（缺省用文本或 `item-序号`） |
| `category` | string | 所属分类 ID（缺省 `general`） |
| `category-title` | string | 分类显示名（缺省同分类 ID；同分类取首个非空值） |
| `category-description` | string | 分类页顶部描述 |
| `section` | string | 分类所属侧边栏分区名（空则不显示分区标题） |
| `group` | string | 分组 ID（同分类内合并） |
| `group-title` | string | 分组标题（空则无标题分组，不显示分隔线） |
| `title` | string | 设置项标题（参与搜索） |
| `description` | string | 设置项描述（参与搜索） |
| `keywords` | string[] | 附加搜索关键词：`keywords="启动,自启"` 或 `:keywords="[...]"` |
| `stacked` | bool | 控件放到文字下方占满行宽（适合滑块、多行输入） |

**子树**渲染为该行的控件（开关、滑块、下拉……），只有可见时才构建。

## 组装规则

- 分类、分组按 `<item>` 的**首次出现顺序**排列，同 ID 自动合并；
- 分类标题/分区名取该分类第一个声明了它的 `<item>`；
- 搜索为大小写不敏感的空白分词匹配，命中分类名、分区名、分组名、标题、描述与关键词。

## 示例

```vue
<template name="settings" theme="onevra">
  <onevra:settings v-model="category" title="偏好设置" @close="closeSettings">
    <!-- 通用 -->
    <item category="general" category-title="通用" section="应用"
          group="startup" group-title="启动"
          title="开机自启" description="登录系统时自动启动应用" keywords="autostart,启动">
      <onevra:switch v-model="autoStart" hide-label />
    </item>
    <item category="general" group="startup"
          title="恢复上次会话" description="启动时打开上次的工作区">
      <onevra:switch v-model="restoreSession" hide-label />
    </item>

    <!-- 声音 -->
    <item category="sound" category-title="声音" section="应用"
          title="音量" description="全局输出音量" stacked>
      <onevra:slider v-model="volume" min="0" max="100" />
    </item>
    <item category="sound" title="提示音" description="操作反馈音效">
      <onevra:select v-model="chime" :options="['无', '轻柔', '清脆']" />
    </item>

    <!-- 关于（无分组） -->
    <item category="about" category-title="关于" section="其他"
          title="版本" description="当前版本号">
      <onevra:badge text="v1.0.0" variant="accent" />
    </item>
  </onevra:settings>
</template>
```

```go
type SettingsVM struct {
    Category       string  `mgv:"category"`
    AutoStart      bool    `mgv:"autoStart"`
    RestoreSession bool    `mgv:"restoreSession"`
    Volume         float64 `mgv:"volume"`
    Chime          string  `mgv:"chime"`
}

func (vm *SettingsVM) CloseSettings() { /* 关闭窗口或对话框 */ }
```

::: tip
`settings` 与对话框组合即为完整设置窗口：外层套 `dialog`（v-model 控制开合），把 `settings` 作为其内容，`@close` 里把对话框置 false。
:::
