package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Emil Kowalski's strong ease-out curve: fast initial response, crisp settle.
var (
	emilEaseOut = ui.CubicBezier(0.23, 1, 0.32, 1)

	pressScaleAnim = ui.Animation{
		Duration: 140 * time.Millisecond,
		Ease:     emilEaseOut,
	}

	hoverColorAnim = ui.Animation{
		Duration:  120 * time.Millisecond,
		Ease:      emilEaseOut,
		Oklab:     true,
		NonMotion: true,
	}
)

// popoverTransition gives click-triggered popovers and the expanded formatting bar
// a crisp origin-aware entrance (scale 0.95 + 6px rise, never scale 0) and faster exit.
func popoverTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     160 * time.Millisecond,
		Ease:         emilEaseOut,
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     emilEaseOut,
		Enter:        &ui.Motion{Scale: 0.95, Y: 6, Opacity: 0},
		Exit:         &ui.Motion{Scale: 0.97, Y: 4, Opacity: 0},
	}
}

// applyTactile adds pointer cursor, smooth Oklab hover fill, and subtle active press scale (0.95).
func applyTactile(el ui.Element, baseBg, hoverBg ui.Color) ui.Element {
	targetBg := baseBg
	if el.Hovered() {
		targetBg = hoverBg
	}
	bg := el.AnimateColor("bg", targetBg, hoverColorAnim)

	targetScale := float32(1.0)
	if el.Pressed() {
		targetScale = 0.95
	}
	sc := el.AnimateTo("press", targetScale, pressScaleAnim)

	return el.Cursor(ui.CursorPointer).Background(bg).Scale(sc, sc)
}
