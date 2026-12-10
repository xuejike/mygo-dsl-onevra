# 组件映射关系文档

本文档记录 onevra 源组件与 mygo-dsl-onevra DSL 标签的映射关系。

## 映射总览

| onevra 源组件 | DSL 标签 | v-model 类型 | 事件 | 槽子节点 |
|--------------|---------|-------------|------|---------|
| `Button` | `button` | - | `click` | - |
| `Switch` | `switch` | `bool` | `change` | - |
| `Tabs` | `tabs` | `int` | - | `tab` |
| `NumberInput` | `number-input` | `float64` | `change`, `submit` | - |
| `IconButton` | `icon-button` | - | `click` | - |
| `ToggleButton` | `toggle-button` | `bool` | `change` | - |
| `HoldToConfirm` | `hold-to-confirm` | `bool` | `confirm` | - |
| `MenuButton` | `menu` | - | `select` | `menu-item`, `menu-separator` |
| `ContextMenu` | `context-menu` | - | `select` | `anchor`, `menu-item`, `menu-separator` |
| `Breadcrumbs` | `breadcrumbs` | `int` | `choose` | - |
| `Sidebar` | `sidebar` | - | - | - |
| `SidebarItem` | `sidebar-item` | - | `click` | - |
| `SidebarSection` | `sidebar-section` | - | - | - |
| `TextBox` | `text-box` | `string` | `change`, `submit` | - |
| `TagInput` | `tag-input` | `[]string` | `change` | - |
| `Text` | `text` | - | - | - |
| `RichText` | `rich-text` | - | - | `span` |
| `Checkbox` | `checkbox` | `bool` | - | - |
| `Radio` | `radio` | `string` | - | - |
| `Select` | `select` | `string` | - | - |
| `NativeSelect` | `native-select` | `string` | - | - |
| `Slider` | `slider` | `float64` | - | - |
| `Rating` | `rating` | `int` | - | - |
| `Calendar` | `calendar` | `time.Time` | - | - |
| `CalendarPicker` | `calendar-picker` | `time.Time` | - | - |
| `TimePicker` | `time-picker` | `time.Time` | - | - |
| `ColorPicker` | `color-picker` | `ui.Color` | - | - |
| `ColorView` | `color-view` | `ui.Color` | - | - |
| `Badge` | `badge` | - | - | - |
| `Dialog` | `dialog` | `bool` | - | - |
| `AlertDialog` | `alert-dialog` | `bool` | `confirm`, `cancel` | - |
| `Popover` | `popover` | `bool` | - | `anchor` |
| `Tooltip` | `tooltip` | - | - | `anchor` |
| `Toasts` | `toasts` | - | - | - |
| `Progress` | `progress` | - | - | - |
| `ProgressRing` | `progress-ring` | - | - | - |
| `Skeleton` | `skeleton` | - | - | - |
| `Spinner` | `spinner` | - | - | - |
| `Stepper` | `stepper` | - | - | - |
| `Accordion` | `accordion` | - | - | `accordion-item` |
| `Collapsible` | `collapsible` | `bool` | - | - |
| `Split` | `split` | `float64` | - | `first`, `second` |
| `ScrollView` | `scroll-view` | - | - | - |
| `ScrollEdgeBar` | `scroll-edge-bar` | - | - | - |
| `Avatar` | `avatar` | - | - | - |
| `Image` | `image` | - | - | - |
| `ImageCompare` | `image-compare` | `float64` | - | `before`, `after` |
| `FileIcon` | `file-icon` | - | - | - |
| `Icon` | `icon` | - | - | - |
| `List` | `list` | - | - | - |
| `GridView` | `grid-view` | - | - | - |
| `Tree` | `tree` | - | - | - |
| `TreeItem` | `tree-item` | `bool` | - | - |
| `TreeVirtualized` | `tree-virtualized` | - | - | `node` |
| `Table` | `table` | - | - | - |
| `TableVirtualized` | `table-virtualized` | - | - | - |
| `Settings` | `settings` | `string` | `close` | `item` |
| `Honeycomb` | `honeycomb` | `string` | `choose`, `press` | `item` |
| `CardStack` | `card-stack` | - | `decide`, `undo`, `reset` | `card` |
| `Carousel` | `carousel` | `int` | `change` | `slide` |
| `FloatingButtonGroup` | `floating-button-group` | - | `click` | `button`, `separator` |
| `AvatarGroup` | `avatar-group` | - | - | `member` |
| `PixelGrid` | `pixel-grid` | - | - | - |
| `chart.Bar/Line/...` | `chart` | - | - | `series`, `slice` |
| `graph.View` | `relation-graph` | - | `open` | `node`, `edge` |
| `treemap.View` | `tree-graph` | - | `open` | `node` |
| `flow.View` | `flow-graph` | `string` | `select`, `open` | `node`, `edge` |
| `command.CommandView` | `command-palette` | `bool` | `activate` | `item` |
| `chat.Conversation` | `conversation` | - | - | - |
| `gesture.Classify` | `gesture` | - | `pan`, `zoom` | - |
| `shaders.SignalField` | `shader-background` | - | - | - |

## 修复记录

### 2026-12-10

1. **IconSpec** - 修复 nil pointer panic
   - 问题：当 `name` 属性指定的 SVG 资源不存在时，`n.SVG("", name)` 会 panic
   - 修复：添加 recover 保护，资源不存在时渲染占位框

2. **ContextMenuSpec** - 修复 anchor 槽渲染
   - 问题：anchor 槽内容未渲染，只创建了空 Box
   - 修复：正确渲染 anchor 槽子节点内容

3. **TextSpec** - 补充缺失属性
   - 新增：`font-size`, `color`, `bold`, `italic`, `single-line`
   - 修复：使用 `el.Element` 传递给 `n.Layout`

4. **TextBoxSpec** - 补充缺失属性
   - 新增：`placeholder`, `lines`, `password`
   - 修复：`Lines(min, max)` 需要两个参数，`Password()` 无参数

5. **HoldToConfirmSpec** - 修复事件触发
   - 问题：长按完成时未触发 `confirm` 事件
   - 修复：调用 `ctrl.Changed()` 检查并触发事件

## 组件统计

- **总组件数**：71 个
- **源文件数**：55 个（部分源文件包含多个组件）
- **v-model 组件**：27 个
- **事件组件**：22 个
- **槽子节点组件**：20 个

## 测试覆盖

- `TestAllComponentsRegistered` - 验证所有组件已注册
- `TestComponentCount` - 验证组件总数
- `TestComponentTagUniqueness` - 验证标签唯一性
- `TestNewComponentsSmoke` - 新增组件冒烟测试
- `TestComponentMappingCorrectness` - 映射关系验证
- `TestComponentVModelTypes` - v-model 类型验证
- `TestComponentSlots` - 槽子节点验证
- `TestComponentEvents` - 事件定义验证
