package onevra

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// BadgeSpec onevra 徽章。
func BadgeSpec() ext.Spec {
	return ext.Spec{
		Tag:         "badge",
		Constructor: "Badge",
		Props: []ext.Prop{
			{Name: "text", Type: ext.String},
			{Name: "variant", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			text := n.Str("text")
			variant := n.Str("variant")
			var opts []components.BadgeOptions
			if variant != "" {
				var opt components.BadgeOptions
				switch variant {
				case "success":
					opt = components.BadgeOptions{Tone: components.BadgeSuccess}
				case "warning":
					opt = components.BadgeOptions{Tone: components.BadgeWarning}
				case "danger":
					opt = components.BadgeOptions{Tone: components.BadgeDanger}
				case "accent":
					opt = components.BadgeOptions{Tone: components.BadgeAccent}
				}
				opts = append(opts, opt)
			}
			components.Badge(c, text, opts...)
		},
	}
}

// DialogSpec onevra 对话框。
func DialogSpec() ext.Spec {
	return ext.Spec{
		Tag:         "dialog",
		Constructor: "Dialog",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Render: func(c *ui.Context, n *ext.Node) {
			open := boolPtr(n)
			label := n.Str("label")
			opts := components.DialogOptions{
				Label: label,
			}
			components.Dialog(c, open, opts, func(panel ui.Element) {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}

// AlertDialogSpec onevra 警告对话框。
func AlertDialogSpec() ext.Spec {
	return ext.Spec{
		Tag:         "alert-dialog",
		Constructor: "AlertDialog",
		Props: []ext.Prop{
			{Name: "title", Type: ext.String},
			{Name: "message", Type: ext.String},
			{Name: "confirm", Type: ext.String},
			{Name: "cancel", Type: ext.String},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"confirm", "cancel"},
		Render: func(c *ui.Context, n *ext.Node) {
			open := boolPtr(n)
			title := n.Str("title")
			message := n.Str("message")
			confirm := n.Str("confirm")
			cancel := n.Str("cancel")
			if confirm == "" {
				confirm = "确定"
			}
			if cancel == "" {
				cancel = "取消"
			}
			opts := components.AlertDialogOptions{
				Title:        title,
				Message:      message,
				ConfirmLabel: confirm,
				CancelLabel:  cancel,
			}
			switch components.AlertDialog(c, open, opts) {
			case components.DialogConfirmed:
				n.Emit("confirm")
			case components.DialogCancelled:
				n.Emit("cancel")
			}
		},
	}
}

// PopoverSpec onevra 弹出框。
func PopoverSpec() ext.Spec {
	return ext.Spec{
		Tag:         "popover",
		Constructor: "Popover",
		Slots:       []string{"anchor"},
		Models:      []ext.Model{{Type: ext.ModelBool}},
		Render: func(c *ui.Context, n *ext.Node) {
			open := boolPtr(n)
			anchorChildren := n.SlotChildren("anchor")
			if len(anchorChildren) == 0 {
				return
			}
			// 渲染 anchor
			anchor := ui.Box(c)
			anchor.Children(func() {
				for _, ch := range anchorChildren {
					if ch.Render != nil {
						ch.Render()
					}
				}
			})
			components.Popover(c, anchor, open, func(panel ui.Element) {
				if n.Children != nil {
					n.Children()
				}
			})
		},
	}
}

// TooltipSpec onevra 工具提示。
func TooltipSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tooltip",
		Constructor: "Tooltip",
		Props: []ext.Prop{
			{Name: "text", Type: ext.String},
		},
		Slots: []string{"anchor"},
		Render: func(c *ui.Context, n *ext.Node) {
			text := n.Str("text")
			anchorChildren := n.SlotChildren("anchor")
			if len(anchorChildren) == 0 {
				return
			}
			// 渲染 anchor
			anchor := ui.Box(c)
			anchor.Children(func() {
				for _, ch := range anchorChildren {
					if ch.Render != nil {
						ch.Render()
					}
				}
			})
			components.Tooltip(c, anchor, text)
		},
	}
}

// ToastsSpec onevra 消息提示。
func ToastsSpec() ext.Spec {
	return ext.Spec{
		Tag:         "toasts",
		Constructor: "Toasts",
		Props: []ext.Prop{
			{Name: "position", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			position := n.Str("position")
			var opts []components.ToastOptions
			if position != "" {
				var opt components.ToastOptions
				switch position {
				case "top":
					opt = components.ToastOptions{Placement: components.ToastTop}
				case "bottom":
					opt = components.ToastOptions{Placement: components.ToastBottom}
				case "top-start":
					opt = components.ToastOptions{Placement: components.ToastTopStart}
				case "top-end":
					opt = components.ToastOptions{Placement: components.ToastTopEnd}
				case "bottom-start":
					opt = components.ToastOptions{Placement: components.ToastBottomStart}
				case "bottom-end":
					opt = components.ToastOptions{Placement: components.ToastBottomEnd}
				}
				opts = append(opts, opt)
			}
			components.Toasts(c, opts...)
		},
	}
}

// ProgressSpec onevra 进度条。
func ProgressSpec() ext.Spec {
	return ext.Spec{
		Tag:         "progress",
		Constructor: "Progress",
		Props: []ext.Prop{
			{Name: "value", Type: ext.Float},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			value := n.Float("value")
			components.Progress(c, value)
		},
	}
}

// ProgressRingSpec onevra 进度环。
func ProgressRingSpec() ext.Spec {
	return ext.Spec{
		Tag:         "progress-ring",
		Constructor: "ProgressRing",
		Props: []ext.Prop{
			{Name: "value", Type: ext.Float},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			value := n.Float("value")
			components.ProgressRing(c, value)
		},
	}
}

// SkeletonSpec onevra 骨架屏。
func SkeletonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "skeleton",
		Constructor: "Skeleton",
		Props: []ext.Prop{
			{Name: "lines", Type: ext.Int},
			{Name: "avatar", Type: ext.Bool},
			{Name: "label", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			lines := n.Int("lines")
			avatar := n.Bool("avatar")
			label := n.Str("label")
			opts := components.SkeletonOptions{}
			if lines > 0 {
				opts.Lines = lines
			}
			if avatar {
				opts.Avatar = true
			}
			if label != "" {
				opts.Label = label
			}
			components.Skeleton(c, opts)
		},
	}
}

// SpinnerSpec onevra 加载动画。
func SpinnerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "spinner",
		Constructor: "Spinner",
		Props: []ext.Prop{
			{Name: "variant", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			variant := n.Str("variant")
			var v components.SpinnerVariant
			switch variant {
			case "spokes":
				v = components.SpinnerSpokes
			default:
				v = components.SpinnerRing
			}
			components.Spinner(c, v)
		},
	}
}

// StepperSpec onevra 步骤条。
func StepperSpec() ext.Spec {
	return ext.Spec{
		Tag:         "stepper",
		Constructor: "Stepper",
		Props: []ext.Prop{
			{Name: "steps", Type: ext.Strings},
			{Name: "current", Type: ext.Int},
			{Name: "vertical", Type: ext.Bool},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			steps := n.Strings("steps")
			current := n.Int("current")
			vertical := n.Bool("vertical")
			var stepperSteps []components.StepperStep
			for _, s := range steps {
				stepperSteps = append(stepperSteps, components.StepperStep{Label: s})
			}
			opts := components.StepperOptions{}
			if vertical {
				opts.Orientation = components.Vertical
			}
			components.Stepper(c, stepperSteps, current, opts)
		},
	}
}
