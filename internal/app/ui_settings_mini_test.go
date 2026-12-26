package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 迷你窗's page shows the mini window's buttons and its place, and each is
// kept; the size returns to its first one by its button.
func TestMiniSettingsPage(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.settingsView.open, a.settingsView.tab = true, settingsMini
	tt := ui.NewTester(a.view, 1000, 1000)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if _, ok := tt.Find("迷你窗示意图"); !ok {
		t.Fatal("the 迷你窗 page shows no picture")
	}
	for _, row := range []struct {
		label string
		field *bool
		want  bool
	}{
		{"爱心", &a.settings.MiniHeart, false},
		{"音量", &a.settings.MiniVolume, false},
		{"锁定", &a.settings.MiniLock, false},
		{"待播清单", &a.settings.MiniQueue, false},
		{"锁定位置和大小", &a.settings.MiniLocked, true},
		{"固定在桌面", &a.settings.MiniDesk, true},
		{"封面旋转", &a.settings.MiniStill, true},
	} {
		was := *row.field
		click(row.label)
		if *row.field == was {
			t.Errorf("%s did not turn", row.label)
		}
		if got := *row.field; got != row.want {
			t.Errorf("%s left %v, want %v", row.label, got, row.want)
		}
	}
	if kept := loadSettingsFrom(a.settings.path); kept.MiniHeart || kept.MiniVolume || kept.MiniLock || kept.MiniQueue ||
		!kept.MiniLocked || !kept.MiniDesk || !kept.MiniStill {
		t.Fatalf("the mini window's choices were not kept: %+v", kept)
	}
	a.settings.MiniW, a.settings.MiniH = 500, 200
	a.redraw()
	tt.Frame()
	click("回到默认大小")
	if a.settings.MiniW != 0 || a.settings.MiniH != 0 {
		t.Error("回到默认大小 did not give the first size")
	}
	if kept := loadSettingsFrom(a.settings.path); kept.MiniW != 0 || kept.MiniH != 0 {
		t.Error("the first size was not kept")
	}
}

// With NM_FRAMES set, saves 迷你窗's page in both themes.
func TestMiniSettingsFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("set NM_FRAMES to a directory to save frames")
	}
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settingsView.open, a.settingsView.tab = true, settingsMini
		tt := ui.NewTester(a.view, 1180, 900)
		tt.SetDark(dark)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		for range 3 {
			tt.Frame()
			tt.Advance(time.Second)
		}
		name := "mini-settings-light.png"
		if dark {
			name = "mini-settings-dark.png"
		}
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

// The picture resizes the mini window as it is dragged, and gives its first
// size back on a double click.
func TestMiniSettingsPictureResizes(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.settingsView.open, a.settingsView.tab = true, settingsMini
	tt := ui.NewTester(a.view, 1000, 1000)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	art, ok := tt.Find("迷你窗示意图")
	if !ok {
		t.Fatal("the mini window's picture is not there")
	}
	from := ui.Point{X: art.X + art.W/2, Y: art.Y + art.H/2}
	tt.Drag(from, ui.Point{X: from.X + 42, Y: from.Y + 30})
	tt.Frame()
	w, h := a.miniSize()
	if w <= miniW || h <= miniH {
		t.Fatalf("a drag did not enlarge the picture's window: %d × %d", w, h)
	}
	if kept := loadSettingsFrom(a.settings.path); kept.MiniW != w || kept.MiniH != h {
		t.Fatalf("the dragged size was not kept: %d × %d", kept.MiniW, kept.MiniH)
	}
	tt.ClickCount(from, 2)
	tt.Frame()
	if w, h := a.miniSize(); w != miniW || h != miniH {
		t.Errorf("a double click left %d × %d, not the first size", w, h)
	}
}
