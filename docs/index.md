---
layout: home

hero:
  name: mygo-dsl-onevra
  text: onevra 组件的声明式 DSL 扩展库
  tagline: "导入即注册 onevra: 命名空间，用 .mgv 模板驱动 60+ 个 onevra 桌面 UI 组件。"
  actions:
    - theme: brand
      text: 快速上手
      link: /guide/getting-started
    - theme: alt
      text: 组件总览
      link: /components/
    - theme: alt
      text: GitHub
      link: https://github.com/xuejike/mygo-dsl-onevra

features:
  - icon: 🧩
    title: onevra 全家桶
    details: 按钮、输入、选择、反馈、布局、内容、图表、关系图、流程图、设置页、命令面板、对话视图、着色器背景等 60+ 组件全部映射为声明式标签。
  - icon: 🏷️
    title: 独立命名空间
    details: 导入即声明 onevra 命名空间，模板中以前缀使用，与核心标签互不干扰；compat 子包可让无前缀 button、switch、tabs、number-input 保持 onevra 外观。
  - icon: 🔗
    title: v-model 与事件
    details: 开关、滑块、轮播、流程图选中等状态用 v-model 双向绑定；click、choose、decide、activate 等事件带参数直达 ViewModel 动作。
  - icon: 📐
    title: 槽子节点数据协议
    details: settings 的 item、chart 的 series、flow-graph 的 node 与 edge 等，以扁平子节点声明结构化数据，由父组件负责组装。
  - icon: 🛡️
    title: 属性隔离校验
    details: onevra 标签只能使用该组件声明的属性，误用核心库专有属性会在 Load 阶段报错并提示可用属性。
  - icon: 🎨
    title: onevra 主题
    details: 注册 onevra 主题（theme=onevra），组件外观与 onevra 设计语言一致，支持深浅色。
---

## 项目关系

**mygo-dsl-onevra** 是三个项目的交汇点：

```
┌─────────────────────────────────────────────────────┐
│                    宿主 Go 应用                       │
│   dsl.Load(...).Render(c, "page")                   │
└───────────────┬─────────────────────────────────────┘
                │
    ┌───────────▼───────────┐
    │       mygo-dsl        │  Vue 风格 .mgv 模板 DSL
    │  （解析/校验/渲染/绑定） │  https://github.com/xuejike/mygo-dsl
    └───────────┬───────────┘
                │ ext.Spec 扩展协议
    ┌───────────▼────────────────┐
    │      mygo-dsl-onevra       │  本库：onevra: 命名空间组件映射
    └───────────┬────────────────┘
                │
    ┌───────────▼───────────┐         ┌───────────────────┐
    │        onevra         │  构建于  │       mygo        │
    │   （桌面 UI 组件库）    │ ───────► │  （Go UI 框架）    │
    └───────────────────────┘         └───────────────────┘
```

| 项目 | 角色 | 链接 |
|------|------|------|
| [mygo](https://github.com/egoist/mygo) | Go 桌面 UI 框架，提供窗口、渲染与基础控件 | GitHub |
| [onevra](https://github.com/oneo-me/onevra) | 构建于 mygo 之上的高质量组件库与设计语言 | GitHub |
| [mygo-dsl](https://github.com/xuejike/mygo-dsl) | Vue 风格声明式 DSL：.mgv 模板、ViewModel 绑定、加载期校验 | [文档](https://xuejike.github.io/mygo-dsl/) |
| **mygo-dsl-onevra** | 本库：把 onevra 组件映射为 `onevra:` 标签，注册 onevra 主题 | GitHub |

## 30 秒速览

```go
import (
    _ "github.com/xuejike/mygo-dsl-onevra"        // onevra: 命名空间 + 主题
    _ "github.com/xuejike/mygo-dsl-onevra/compat" // 可选：无前缀标签保持 onevra 外观
)
```

```vue
<template name="demo" theme="onevra">
  <column padding="20" gap="12" fill>
    <onevra:tabs v-model="tab" :labels="['图表', '流程']" segmented />

    <onevra:chart v-if="tab == 0" type="bar" :labels="['一', '二', '三']">
      <series label="收入" :values="[3, 5, 4]" />
    </onevra:chart>

    <onevra:flow-graph v-else height="220">
      <node id="start" label="开始" description="入口" />
      <node id="end" label="结束" />
      <edge source="start" target="end" label="完成" />
    </onevra:flow-graph>
  </column>
</template>
```
