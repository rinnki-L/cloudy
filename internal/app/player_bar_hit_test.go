package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// A docked player bar lies over the page: a click on its blank room must
// stop at the bar, not play the song row under it, while its buttons, wheel
// and progress drag still work (#781).
func TestDockedPlayerBarTakesClicksOverThePage(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.BarDocked = true
	var tracks []music.Track
	for i := int64(1); i <= 30; i++ {
		tracks = append(tracks, fixtureTrack(i, music.Track{Name: fmt.Sprintf("歌曲 %02d", i), Artists: []music.Artist{{Name: "歌手"}}, Duration: 200000}))
	}
	a.playlists[neteaseRef(42)] = new(fixtureList(music.Playlist{ID: "42", Name: "测试歌单", Tracks: tracks}))
	a.route = route{page: pagePlaylist, ref: neteaseRef(42)}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 1000)
	tt.Advance(time.Second)
	tt.Frame()
	under, ok := tt.Find("歌曲 27")
	if !ok {
		t.Fatal("no song row under the bar")
	}
	bar := a.barBox.Bounds()
	if under.Y < bar.Y || under.Y+under.H > bar.Y+bar.H {
		t.Fatalf("song row %+v is not under the docked bar %+v", under, bar)
	}
	// The bar's blank room above the controls: without the bar taking it,
	// the press reaches the row under it.
	tt.ClickAt(ui.Point{X: under.X + 40, Y: bar.Y + 4})
	tt.Frame()
	if tr := a.pl.Current(); tr != nil {
		t.Fatalf("a click on the bar's blank room played %q from the page under it", tr.Name)
	}
	// The song above the bar still plays where it shows.
	above, ok := tt.Find("歌曲 26")
	if !ok || above.Y >= bar.Y {
		t.Fatalf("no song row above the bar: %+v", above)
	}
	tt.ClickAt(ui.Point{X: above.X + 40, Y: above.Y + 10})
	tt.Frame()
	if tr := a.pl.Current(); tr == nil || tr.Name != "歌曲 26" {
		t.Fatalf("the row above the bar did not play: %v", tr)
	}

	// Its own controls still take the pointer: next, the progress drag, and
	// the wheel on the speaker.
	a.pl.Cue([]music.Track{fixtureTrack(1, music.Track{Name: "一", Duration: 200000}), fixtureTrack(2, music.Track{Name: "二", Duration: 200000})})
	a.volume = 0.5
	a.pl.SetVolume(0.5)
	a.redraw()
	tt.Frame()
	if err := tt.Click("下一首"); err != nil {
		t.Fatal(err)
	}
	if tr := a.pl.Current(); tr == nil || tr.Name != "二" {
		t.Fatalf("下一首 on the docked bar did not play the next song: %v", tr)
	}
	progress := barElement(t, tt, "播放进度")
	tt.Drag(ui.Point{X: progress.X + progress.W/4, Y: progress.Y + progress.H/2},
		ui.Point{X: progress.X + 3*progress.W/4, Y: progress.Y + progress.H/2})
	if pos := a.pl.Position(); pos < 140*time.Second || pos > 160*time.Second {
		t.Fatalf("dragging the docked bar's progress went to %v", pos)
	}
	volume := barElement(t, tt, "音量")
	tt.Scroll(ui.Point{X: volume.X + volume.W/2, Y: volume.Y + volume.H/2}, 0, -1000)
	if a.volume <= 0.5 {
		t.Fatalf("the wheel on the docked bar's speaker left the volume at %v", a.volume)
	}
}
