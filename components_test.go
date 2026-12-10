package onevra

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestSpecificComponents 测试特定组件的关键功能。
func TestSpecificComponents(t *testing.T) {
	t.Run("badge variants", func(t *testing.T) {
		spec := BadgeSpec()
		for _, variant := range []string{"", "success", "warning", "danger", "accent"} {
			node := &ext.Node{
				Tag:   "badge",
				Props: map[string]any{"text": "测试", "variant": variant},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				spec.Render(c, node)
			}, 200, 100)
			tt.Frame()
		}
	})

	t.Run("spinner variants", func(t *testing.T) {
		spec := SpinnerSpec()
		for _, variant := range []string{"", "ring", "spokes"} {
			node := &ext.Node{
				Tag:   "spinner",
				Props: map[string]any{"variant": variant},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				spec.Render(c, node)
			}, 100, 100)
			tt.Frame()
		}
	})

	t.Run("progress values", func(t *testing.T) {
		spec := ProgressSpec()
		for _, value := range []float64{0, 0.5, 1.0} {
			node := &ext.Node{
				Tag:   "progress",
				Props: map[string]any{"value": value},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				spec.Render(c, node)
			}, 200, 20)
			tt.Frame()
		}
	})

	t.Run("scroll-view axes", func(t *testing.T) {
		spec := ScrollViewSpec()
		for _, axes := range []string{"vertical", "horizontal", "both"} {
			node := &ext.Node{
				Tag:   "scroll-view",
				Props: map[string]any{"axes": axes},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				spec.Render(c, node)
			}, 200, 200)
			tt.Frame()
		}
	})

	t.Run("avatar status", func(t *testing.T) {
		spec := AvatarSpec()
		for _, status := range []string{"", "online", "offline"} {
			node := &ext.Node{
				Tag:   "avatar",
				Props: map[string]any{"name": "测试用户", "status": status},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				spec.Render(c, node)
			}, 100, 100)
			tt.Frame()
		}
	})
}
