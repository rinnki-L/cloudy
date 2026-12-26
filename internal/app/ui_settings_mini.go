package app

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 迷你窗's page: the mini window in small, at the size it is set to, and
// the buttons, the way it stays on the desktop and its record turning.

// miniPageArtH is how tall the page's picture is.
const miniPageArtH = 236

func (a *app) settingsMiniPage(k *settingsKit) {
	if k.probe || k.searching {
		a.miniButtonRows(k)
		a.miniWindowRows(k)
		k.group("大小", func() {
			w, h := a.miniSize()
			k.stateRow("窗口大小", fmt.Sprintf("%d × %d", w, h), func() {
				k.button("mini-default-size", "回到默认大小", nil, false, false).OnClick(func() { a.resetMiniSize() })
			})
		})
		return
	}
	k.lead("", func() {
		a.miniPagePicture()
		ui.Row().Style(s.Height(52), s.PaddingX(16), s.Gap(12), s.Align(s.Center)).
			Draw(func(p *ui.Painter, r ui.Rect) { a.barFill(p, r, k.ink, barLast) }).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(now(func() string {
					w, h := a.miniSize()
					return fmt.Sprintf("%d × %d", w, h)
				})).Style(s.FontSize(14))
				ui.Text("拖动预览调整大小，双击回到默认大小").Style(s.FontSize(12), s.TextColor(k.ink.muted), s.SingleLine(true))
			})
			k.button("mini-default-size", "回到默认大小", nil, false, false).OnClick(func() { a.resetMiniSize() })
		})
	})
	a.miniButtonRows(k)
	a.miniWindowRows(k)
}

// miniButtonRows sets which of the mini window's buttons show.
func (a *app) miniButtonRows(k *settingsKit) {
	st := &a.settings
	k.group("按钮", func() {
		k.row("爱心", "显示喜欢按钮，喜欢正在播放的歌", func() {
			k.toggle("mini-heart", "爱心", &st.MiniHeart, false, nil)
		})
		k.row("音量", "显示音量按钮和滑块", func() {
			k.toggle("mini-volume", "音量", &st.MiniVolume, false, nil)
		})
		k.row("锁定", "显示锁定位置和大小的按钮", func() {
			k.toggle("mini-lock", "锁定", &st.MiniLock, false, nil)
		})
		k.row("待播清单", "显示打开待播清单的按钮", func() {
			k.toggle("mini-queue", "待播清单", &st.MiniQueue, false, nil)
		})
	})
}

// miniWindowRows sets where the mini window stays and whether its record
// turns. 封面旋转 stops both windows' covers; this one keeps only the mini
// window still.
func (a *app) miniWindowRows(k *settingsKit) {
	st := &a.settings
	k.group("窗口", func() {
		k.row("锁定位置和大小", "迷你窗不能拖动，也不能从边缘调整大小", func() {
			k.toggle("mini-locked", "锁定位置和大小", &st.MiniLocked, false, func() {
				if a.more.miniResize.key != "" {
					a.endMiniResize()
				}
			})
		})
		k.row("固定在桌面", "在桌面上，被其他窗口盖住，而不是总在最前", func() {
			k.toggle("mini-desk", "固定在桌面", &st.MiniDesk, false, a.applyMiniLayer)
		})
		k.row("封面旋转", "唱片转动：只让迷你窗的封面停住；「外观」里的封面旋转关掉时两处都停", func() {
			k.toggle("mini-spin", "封面旋转",
				func() bool { return st.BarSpin && !st.MiniStill },
				func() bool { return !st.BarSpin },
				func() { st.MiniStill = !st.MiniStill })
		})
	})
}

// miniPagePicture is the mini window in small, at the size it is set to:
// its cover, its words, the buttons it shows, its size's shape. A press on
// it and a drag resize it as the window's own edges do; a double click
// gives it its first size again.
func (a *app) miniPagePicture() {
	st := &a.settings
	art := ui.Box().Style(s.Height(miniPageArtH), s.TextColor(white.Alpha(0.85))).Style(s.Cursor(s.CursorResizeNWSE)).Label("迷你窗示意图")
	var drag struct {
		on    bool
		fromW int
		fromH int
		at    ui.Point
		scale float32
	}
	art.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2:
			a.resetMiniSize()
		case ev.Kind == ui.PointerPress && ev.Button == 0 && a.onMiniPageArt(ev.X, ev.Y):
			w, h := a.miniSize()
			drag.on, drag.fromW, drag.fromH = true, w, h
			drag.at, drag.scale = ev.Window, a.settingsView.miniScale
			if drag.scale <= 0 {
				drag.scale = 1
			}
		case !drag.on:
		case ev.Kind == ui.PointerMove:
			dx := int(math.Round(float64((ev.Window.X - drag.at.X) / drag.scale)))
			dy := int(math.Round(float64((ev.Window.Y - drag.at.Y) / drag.scale)))
			a.setMiniSize(drag.fromW+dx, drag.fromH+dy)
			a.redraw()
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			drag.on = false
			st.save()
			a.redraw()
		}
	})
	art.Draw(drawn(func(p painter, r ui.Rect) { a.drawMiniPage(p, r) }))
	redrawn(art, func() {
		_, _ = a.miniSize()
		_ = a.pal.dark
		_ = a.thumbTint()
		_ = st.BarSpin
		_ = st.MiniStill
		_ = a.motion
		_ = st.MiniHeart
		_ = st.MiniVolume
		_ = st.MiniLock
		_ = st.MiniQueue
	})
}

// onMiniPageArt reports whether x, y, in the picture's box, are on the mini
// window drawn there.
func (a *app) onMiniPageArt(x, y float32) bool {
	r := a.settingsView.miniArt
	return r.W > 0 && x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// drawMiniPage paints the mini window at its size, within r.
func (a *app) drawMiniPage(p painter, r ui.Rect) {
	st := &a.settings
	mw, mh := a.miniSize()
	const padX, padY = 30, 22
	scale := min((r.W-2*padX)/float32(mw), (r.H-2*padY)/float32(mh))
	scale = max(scale, 0.05)
	w, h := float32(mw)*scale, float32(mh)*scale
	box := ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h}
	a.settingsView.miniArt = ui.Rect{X: box.X - r.X, Y: box.Y - r.Y, W: box.W, H: box.H}
	a.settingsView.miniScale = scale
	layout := miniLayoutOf(float32(mw), float32(mh))
	radius := miniRadius(layout, float32(mh)) * scale
	base := a.miniSurface()
	p.Shadow(box, radius, 0, 10*scale+3, 28*scale+4, -5*scale, s.RGBA(0, 0, 0, 0.42))
	p.FillGradient(box, ui.LinearGradient{Angle: 160, Stops: []ui.GradientStop{
		{Color: base.Mix(white, 0.1), At: 0},
		{Color: base.Mix(black, 0.16), At: 1},
	}}, radius)
	p.Stroke(box, white.Alpha(0.14), radius, 1)
	at := func(x, y, w, h float32) ui.Rect {
		return ui.Rect{X: box.X + x*scale, Y: box.Y + y*scale, W: w * scale, H: h * scale}
	}
	ink := func(a float32) s.Color { return white.Alpha(a) }
	era := func(c s.Color, r ui.Rect, radius float32) { p.Fill(r, c, radius*scale) }

	if layout == miniSquare {
		// The cover fills it, and what is over it sits on a shade.
		p.FillGradient(box, ui.LinearGradient{Angle: 160, Stops: []ui.GradientStop{
			{Color: base.Mix(a.thumbTint(), 0.5), At: 0},
			{Color: base.Mix(black, 0.3), At: 1},
		}}, radius)
		p.FillGradient(box, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: s.RGBA(0, 0, 0, 0), At: 0.45},
			{Color: s.RGBA(0, 0, 0, 0.72), At: 1},
		}}, radius)
	}
	// The cover or the record, according to the layout.
	var disc ui.Rect
	switch layout {
	case miniStrip:
		d := float32(mh) - 20
		disc = at(12, 10, d, d)
	case miniStandard:
		disc = at(14, 12, 72, 72)
	case miniCard:
		side := min(float32(mh)-32, float32(mw)*0.42)
		side = min(side, 300)
		disc = at(18, 16, side, side)
	}
	if layout != miniSquare {
		a.drawMiniPageDisc(p, disc, scale, a.miniSpins())
	}
	// Where the words and controls are.
	titleX := float32(0)
	if layout == miniStrip {
		titleX = 12 + float32(mh) - 20 + 10
	} else if layout == miniStandard {
		titleX = 14 + 72 + 13
	} else if layout == miniCard {
		side := min(float32(mh)-32, float32(mw)*0.42)
		side = min(side, 300)
		titleX = 18 + side + 18
	}
	titleY := float32(12)
	titleW := float32(mw) - titleX - 82
	if layout == miniSquare {
		titleX, titleY = 18, float32(mh)*0.55
		titleW = float32(mw) - 36
	}
	if titleW > 20 {
		if layout == miniSquare {
			// The lyrics' place, then the title.
			era(ink(0.5), at(titleX, titleY-12, titleW*0.72, 3), 2)
			era(ink(0.9), at(titleX, titleY, min(titleW, 220), 8), 4)
			era(ink(0.36), at(titleX, titleY+14, min(titleW*0.6, 150), 5), 3)
		} else {
			era(ink(0.9), at(titleX, titleY, min(titleW, 180), 8), 4)
			era(ink(0.36), at(titleX, titleY+14, min(titleW*0.62, 120), 5), 3)
		}
	}
	// The controls, with the heart where it is shown.
	controlY := float32(mh) - 30
	if layout == miniStrip {
		controlY = (float32(mh) - 18) / 2
	} else if layout == miniCard {
		controlY = float32(mh) - 36
	} else if layout == miniSquare {
		controlY = float32(mh) - 32
	}
	controlX := titleX
	if layout == miniStrip {
		controlX = titleX + min(titleW*0.6, 120)
	}
	icon := func(svg *ui.SVG, x, y, size float32) {
		p.Icon(svg, at(x, y, size, size), white.Alpha(0.85))
	}
	if layout == miniStrip || layout == miniStandard || layout == miniCard || layout == miniSquare {
		icon(iconPrev, controlX, controlY, 15)
		icon(iconPause, controlX+22, controlY-2, 19)
		icon(iconNext, controlX+44, controlY, 15)
		if st.MiniHeart {
			icon(iconHeart2, controlX+70, controlY+1, 13)
		}
	}
	// The volume, where it is shown and there is room.
	if st.MiniVolume {
		vx := float32(mw) - 150
		if layout == miniSquare || layout == miniCard {
			vx = float32(mw) - 138
		}
		if vx > controlX+100 && vx+120 < float32(mw)-12 {
			icon(iconVolume, vx, controlY+1, 13)
			p.Fill(at(vx+18, controlY+8, 90, 3), white.Alpha(0.22), 2)
			p.Fill(at(vx+18, controlY+8, 38, 3), white.Alpha(0.72), 2)
		}
	}
	// The buttons at the window's corner.
	rx := float32(mw) - 12 - 18
	rightY := float32(10)
	if layout == miniStandard || layout == miniCard {
		rightY = 12
	}
	icon(iconExpand, rx, rightY, 14)
	rx -= 20
	if st.MiniQueue {
		icon(iconQueue, rx, rightY, 14)
		rx -= 20
	}
	if st.MiniLock {
		icon(iconLock, rx, rightY, 14)
	}
	// The grip, saying the picture may be resized.
	for i := range 3 {
		o := float32(i) * 4
		p.Fill(ui.Rect{X: box.X + box.W - 7 - o, Y: box.Y + box.H - 4, W: 2, H: 2}, white.Alpha(0.35), 1)
		p.Fill(ui.Rect{X: box.X + box.W - 4, Y: box.Y + box.H - 7 - o, W: 2, H: 2}, white.Alpha(0.35), 1)
	}
}

// drawMiniPageDisc paints the record in the picture: a dark disc with its
// grooves and the cover's tint at the middle.
func (a *app) drawMiniPageDisc(p painter, d ui.Rect, scale float32, turning bool) {
	if d.W <= 0 {
		return
	}
	radius := d.W / 2
	p.Shadow(d, radius, 0, 4*scale, 10*scale, -3*scale, s.RGBA(0, 0, 0, 0.4))
	p.Fill(d, s.Hex("#1b1b20"), radius)
	p.FillGradient(d, ui.LinearGradient{Angle: 150, Stops: []ui.GradientStop{
		{Color: white.Alpha(0.1), At: 0},
		{Color: s.RGBA(0, 0, 0, 0), At: 0.5},
		{Color: s.RGBA(0, 0, 0, 0.25), At: 1},
	}}, radius)
	for _, k := range []float32{0.14, 0.26, 0.38} {
		inset := d.W * k
		p.Stroke(ui.Rect{X: d.X + inset, Y: d.Y + inset, W: d.W - 2*inset, H: d.H - 2*inset}, white.Alpha(0.07), (d.W-2*inset)/2, 1)
	}
	label := d.W * 0.24
	center := ui.Rect{X: d.X + d.W/2 - label/2, Y: d.Y + d.H/2 - label/2, W: label, H: label}
	p.Fill(center, a.thumbTint(), label/2)
	if turning {
		p.Fill(ui.Rect{X: d.X + d.W*0.16, Y: d.Y + d.W*0.16, W: d.W * 0.07, H: d.W * 0.07}, white.Alpha(0.18), d.W*0.035)
	}
}
