# 命名空间与 compat

## onevra: 前缀

导入本库后，`init()` 会调用 `ext.ClaimNamespace("onevra")` 声明命名空间，并把全部组件 Spec 注册到其下。模板中以 `onevra:` 前缀使用：

```vue
<onevra:button label="确定" variant="primary" @click="ok" />
<onevra:text-box v-model="name" placeholder="请输入" />
```

未导入本库时，加载器会给出针对性提示：

```
v.mgv:2:3: 命名空间 onevra 未声明，请导入 github.com/xuejike/mygo-dsl-onevra
```

命名空间是**进程级**的：一个程序里只能声明一次；重复导入不会重复注册（Go 的 import 去重保证）。

## 与核心标签的关系

`button`、`switch`、`tabs`、`number-input` 在核心库与 onevra 中同时存在。默认互不干扰：

| 写法 | 渲染实现 |
|------|---------|
| `<button>` | mygo-dsl 核心映射（mygo ui 基础样式） |
| `<onevra:button>` | onevra 样式 |

其余 onevra 组件（`dialog`、`chart`、`settings`……）核心库没有对应标签，只能用 `onevra:` 前缀。

## compat 覆盖层

历史模板希望**无前缀标签也渲染为 onevra 外观**时，额外导入 compat 子包：

```go
import _ "github.com/xuejike/mygo-dsl-onevra/compat"
```

compat 通过 `ext.Override` 把无前缀的 `button`、`switch`、`tabs`、`number-input` 覆盖为 onevra 实现。注意：

- 覆盖是**进程级**的，只在导入时发生；
- `dsl.Load` 使用 `WithoutGlobals()` 时忽略覆盖层（仍使用核心基础层实现）；
- 覆盖后属性表也切换为 onevra 版本的声明。

## 属性隔离

`onevra:` 标签只接受该组件 Spec 声明的属性。误用核心库专有属性时，加载期报错并提示可用属性：

```
v.mgv:2:3: 命名空间 onevra 下没有组件 "xxx"，可用组件: accordion, alert-dialog, ...（是否想用 onevra:yyy？）
```

未在 Spec 声明的属性不会直接报错，而是**降级为警告**并尝试反射透传：按 kebab-case → PascalCase 找到底层 `ui.Element` 的同名链式方法（如 `font-size` → `FontSize`）后透传，方法不存在或类型不符时静默跳过。这一机制由 mygo-dsl 提供，详见 [mygo-dsl · 内置组件](https://xuejike.github.io/mygo-dsl/guide/components)。

## "onevra" 主题

导入本库同时注册名为 `onevra` 的主题（`dsl.RegisterTheme("onevra", theme.Apply)`）：

```vue
<template name="app" theme="onevra">
  ...
</template>
```

主题决定 onevra 组件的全部设计 token（颜色、间距、圆角、字号），并跟随系统深浅色。需要自定义时，可在宿主代码里用 `dsl.RegisterTheme` 注册其他主题名。
