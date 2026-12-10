// 示例：全组件展示。运行方式（仓库根目录）：go run ./examples/showcase
package main

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"

	// 导入即注册 onevra: 组件与 "onevra" 主题
	_ "github.com/xuejike/mygo-dsl-onevra"
	// compat：无前缀 button/switch/tabs/number-input 保持 onevra 外观
	_ "github.com/xuejike/mygo-dsl-onevra/compat"
)

//go:embed ui
var uiFS embed.FS

// ShowcaseVM 全组件展示 ViewModel
type ShowcaseVM struct {
	// 导航
	Tab int `mgv:"tab"`

	// 操作与导航
	ButtonClicked int    `mgv:"buttonClicked"`
	ToggleState   bool   `mgv:"toggleState"`
	MenuAction    string `mgv:"menuAction"`

	// 文本输入
	TextBoxValue  string   `mgv:"textBoxValue"`
	TagInputValue []string `mgv:"tagInputValue"`

	// 选择与数值
	CheckboxValue bool    `mgv:"checkboxValue"`
	SwitchValue   bool    `mgv:"switchValue"`
	RadioValue    string  `mgv:"radioValue"`
	SelectValue   string  `mgv:"selectValue"`
	NativeSelect  string  `mgv:"nativeSelect"`
	NumberValue   float64 `mgv:"numberValue"`
	SliderValue   float64 `mgv:"sliderValue"`
	RatingValue   int     `mgv:"ratingValue"`
	DateValue     string  `mgv:"dateValue"`
	TimeValue     string  `mgv:"timeValue"`
	ColorValue    string  `mgv:"colorValue"`

	// 反馈与浮层
	DialogOpen    bool    `mgv:"dialogOpen"`
	AlertDialog   bool    `mgv:"alertDialog"`
	PopoverOpen   bool    `mgv:"popoverOpen"`
	ProgressValue float64 `mgv:"progressValue"`
	StepperIndex  int     `mgv:"stepperIndex"`

	// 布局
	SplitPos    float64 `mgv:"splitPos"`
	Collapsible bool    `mgv:"collapsible"`

	// 内容
	ImageComparePos float64 `mgv:"imageComparePos"`
	TreeExpand      bool    `mgv:"treeExpand"`
	ListCount       int     `mgv:"listCount"`

	// 进阶组件
	SettingsTab    string `mgv:"settingsTab"`
	HoneycombIndex string `mgv:"honeycombIndex"`
	CarouselIndex  int    `mgv:"carouselIndex"`
}

func (vm *ShowcaseVM) OnButtonClick() {
	vm.ButtonClicked++
	fmt.Printf("按钮点击次数: %d\n", vm.ButtonClicked)
}

func (vm *ShowcaseVM) OnHoldComplete() {
	fmt.Println("长按确认完成")
}

func (vm *ShowcaseVM) OnMenuSelect() {
	fmt.Printf("菜单选择: %s\n", vm.MenuAction)
}

func (vm *ShowcaseVM) OnDialogConfirm() {
	fmt.Println("对话框确认")
	vm.DialogOpen = false
}

func (vm *ShowcaseVM) OnDialogCancel() {
	fmt.Println("对话框取消")
	vm.DialogOpen = false
}

func (vm *ShowcaseVM) OnAlertConfirm() {
	fmt.Println("警告对话框确认")
	vm.AlertDialog = false
}

func (vm *ShowcaseVM) OnAlertCancel() {
	fmt.Println("警告对话框取消")
	vm.AlertDialog = false
}

func (vm *ShowcaseVM) OnSubmit() {
	fmt.Printf("提交: %s\n", vm.TextBoxValue)
}

func (vm *ShowcaseVM) StepperPrev() {
	if vm.StepperIndex > 0 {
		vm.StepperIndex--
	}
}

func (vm *ShowcaseVM) StepperNext() {
	if vm.StepperIndex < 3 {
		vm.StepperIndex++
	}
}

func main() {
	doc, err := dsl.Load(uiFS, []string{"ui/showcase.mgv"},
		dsl.WithViewModel("showcase", &ShowcaseVM{
			Tab:             0,
			RadioValue:      "light",
			SelectValue:     "中",
			NativeSelect:    "低",
			NumberValue:     50,
			SliderValue:     60,
			RatingValue:     3,
			ProgressValue:   45,
			SplitPos:        50,
			ImageComparePos: 50,
			ListCount:       10,
			TagInputValue:   []string{"标签1", "标签2"},
			DateValue:       "2026-12-10",
			TimeValue:       "14:30",
			ColorValue:      "#3b82f6",
			HoneycombIndex:  "A",
		}))
	if err != nil {
		panic(err)
	}

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:  "mygo-dsl-onevra 全组件展示",
		Width:  1200,
		Height: 800,
		Content: ui.View(func(c *ui.Context) {
			doc.Render(c, "showcase")
		}),
	})
	w.Show()
	mygo.App.Run()
}
