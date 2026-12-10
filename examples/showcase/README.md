# 全组件展示示例

这个示例展示了 mygo-dsl-onevra 的所有 59 个组件，按功能分类组织在 10 个标签页中。

## 运行方式

在仓库根目录执行：

```bash
go run ./examples/showcase
```

## 组件分类

### 基础组件（Tab 0-5）

1. **操作与导航** (Tab 0)
   - button, icon-button, toggle-button, hold-to-confirm
   - menu, context-menu, tabs, breadcrumbs
   - sidebar, sidebar-item, sidebar-section

2. **文本输入** (Tab 1)
   - text-box, tag-input, text, rich-text

3. **选择与数值** (Tab 2)
   - checkbox, switch, radio, select, native-select
   - number-input, slider, rating
   - calendar-picker, time-picker, color-picker, color-view

4. **反馈与浮层** (Tab 3)
   - badge, dialog, alert-dialog, popover, tooltip, toasts
   - progress, progress-ring, skeleton, spinner, stepper

5. **布局** (Tab 4)
   - accordion, collapsible, split, scroll-view, scroll-edge-bar

6. **内容** (Tab 5)
   - avatar, image, image-compare, file-icon, icon
   - list, grid-view, tree, tree-item, tree-virtualized
   - table, table-virtualized

### 进阶组件（Tab 6-9）

7. **设置面板** (Tab 6)
   - settings

8. **展示组件** (Tab 7)
   - honeycomb, card-stack, carousel
   - floating-button-group, avatar-group, pixel-grid

9. **数据可视化** (Tab 8)
   - chart (bar/line/donut), relation-graph, tree-graph, flow-graph

10. **交互与背景** (Tab 9)
    - command-palette, conversation, gesture, shader-background

## 交互说明

- 左侧 sidebar 切换不同标签页
- 每个组件都有实际交互，可以测试各种状态
- 部分组件支持 v-model 双向绑定
- 部分组件支持事件触发（@click, @confirm 等）

## 技术要点

- 使用 `embed.FS` 将模板嵌入二进制
- ViewModel 通过结构体字段绑定状态
- 方法作为事件处理器（如 `@click="onButtonClick"`）
- compat 包提供无前缀的 button/switch/tabs/number-input
