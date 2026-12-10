# 快速上手

## 安装

```bash
go get github.com/xuejike/mygo-dsl-onevra
```

要求 Go 1.27+，依赖 [mygo](https://github.com/egoist/mygo) v0.11.1+、onevra `source` v0.2026.19+ 与 [mygo-dsl](https://github.com/xuejike/mygo-dsl)。

## 导入即注册

在宿主代码中匿名导入，即注册 `onevra:` 命名空间、全部组件与 `"onevra"` 主题：

```go
import (
    _ "github.com/xuejike/mygo-dsl-onevra"

    // 可选：无前缀 button/switch/tabs/number-input 也保持 onevra 外观
    _ "github.com/xuejike/mygo-dsl-onevra/compat"
)
```

## 第一个模板

`ui/hello.mgv`：

```vue
<template name="hello" theme="onevra">
  <column padding="20" gap="12" fill>
    <onevra:text font-size="18">设置</onevra:text>

    <onevra:switch v-model="autoStart" label="开机自启" />
    <onevra:slider v-model="volume" min="0" max="100" />
    <onevra:badge :text="status" variant="success" />

    <onevra:button label="保存" variant="primary" @click="save" />
  </column>
</template>
```

宿主 Go 代码：

```go
package main

import (
    "embed"
    "fmt"

    "github.com/egoist/mygo"
    "github.com/egoist/mygo/ui"
    "github.com/xuejike/mygo-dsl/dsl"

    _ "github.com/xuejike/mygo-dsl-onevra"
)

//go:embed ui
var uiFS embed.FS

type HelloVM struct {
    AutoStart bool    `mgv:"autoStart"`
    Volume    float64 `mgv:"volume"`
    Status    string  `mgv:"status"`
}

func (vm *HelloVM) Save() {
    fmt.Printf("保存: autoStart=%v volume=%.0f\n", vm.AutoStart, vm.Volume)
}

func main() {
    doc, err := dsl.Load(uiFS, []string{"ui/hello.mgv"},
        dsl.WithViewModel("hello", &HelloVM{Volume: 60, Status: "运行中"}))
    if err != nil {
        panic(err)
    }

    w := mygo.NewWindow(mygo.WindowOptions{
        Title:  "mygo-dsl-onevra 示例",
        Width:  480,
        Height: 360,
        Content: ui.View(func(c *ui.Context) {
            doc.Render(c, "hello")
        }),
    })
    w.Show()
    mygo.App.Run()
}
```

要点：

- `theme="onevra"` 启用 onevra 主题（由本库注册）；
- `v-model` 绑定 ViewModel 字段（`mgv` tag 声明模板侧名字），双向同步；
- `@click="save"` 绑定 ViewModel 方法；
- 加载期完成组件/属性/事件校验，错误带 `文件:行:列` 定位。

模板语法、表达式、ViewModel 的完整说明见 [mygo-dsl 文档](https://xuejike.github.io/mygo-dsl/guide/syntax)。

## 运行仓库示例

```bash
git clone https://github.com/xuejike/mygo-dsl-onevra
cd mygo-dsl-onevra
go run ./examples/settings
```

## 本站文档的本地预览

文档站基于 VitePress（pnpm）：

```bash
pnpm install
pnpm docs:dev     # 本地预览
pnpm docs:build   # 构建静态站
```

## 下一步

- [命名空间与 compat](/guide/namespace)：`onevra:` 前缀的解析规则与无前缀覆盖；
- [属性、v-model 与事件](/guide/conventions)：通用布局属性与绑定约定；
- [槽子节点](/guide/slot-children)：`<item>`/`<series>`/`<node>` 等数据声明协议；
- [组件总览](/components/)：全部组件参考。
