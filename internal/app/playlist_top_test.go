package app

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The strip over a scrolled playlist holds its cover, name and play button
// centred in it, and keeps its height whatever the font (#108).
func TestPlaylistTopCentresItsButton(t *testing.T) {
	a := newTestApp()
	a.motion = motionOff
	a.playlists[neteaseRef(42)] = new(fixtureList(music.Playlist{ID: "42", Name: "测试歌单"}))
	a.route = route{page: pagePlaylist, ref: neteaseRef(42)}
	tt := ui.NewTester(func() {
		a.liveHere()
		ui.Row().Style(s.Height(60), s.Align(s.Center)).Children(func() { a.playlistTop() })
		// The page under the strip, scrolled past its header.
		ui.ScrollView().TrackScroll(a.pageScroll).Style(s.Height(100)).Children(func() {
			ui.Box().Style(s.Height(2000), s.Shrink(0))
		})
	}, 600, 160)
	tt.Frame()
	a.pageScroll.ScrollTo(0, 1000)
	a.redraw()
	tt.Frame()
	a.redraw()
	tt.Advance(time.Second)
	up, ok1 := tt.Find("回到歌单开头")
	play, ok2 := tt.Find("播放")
	if !ok1 || !ok2 {
		t.Fatalf("found up=%v play=%v in %v", ok1, ok2, tt.Texts())
	}
	if d := (up.Y + up.H/2) - (play.Y + play.H/2); d > 0.5 || d < -0.5 {
		t.Fatalf("button %.1f off the strip's middle: up %+v, play %+v", d, up, play)
	}
}

// In plain material, a scrolled playlist's compact header stands on one solid
// shelf across the strip, under the window and page buttons as well as the
// playlist's own, so songs scrolling beneath cannot show through the controls.
func TestPlaylistTopShelfBacksTheWholeStrip(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	// Plain panes: the shelf is one solid color, whatever is behind it.
	a.settings.GlobalGlass, a.settings.GlassPanels, a.settings.LiquidGlass = false, false, false
	a.settings.SidebarGlass, a.settings.MainGlass = false, false
	ref := neteaseRef(42)
	pl := fixtureList(music.Playlist{ID: "42", Name: "测试歌单"})
	for i := range 60 {
		pl.Tracks = append(pl.Tracks, fixtureTrack(int64(i+1), music.Track{Name: "列表里的歌"}))
	}
	a.playlists[ref] = &pl
	a.route = route{page: pagePlaylist, ref: ref}
	a.history = []route{{page: pageHome}}
	tt := ui.NewTester(a.view, 1000, 700)
	tt.SetDark(true)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
	tt.Advance(time.Second)
	tt.Frame()
	mini, ok := tt.Find("迷你窗口")
	if !ok {
		t.Fatal("no mini-window button over the playlist")
	}
	// One in the open middle of the strip, one beside the controls at its end.
	for _, pt := range []ui.Point{{X: 700, Y: 20}, {X: mini.X - 24, Y: 20}} {
		if got := tt.Image().RGBAAt(int(pt.X), int(pt.Y)); !near(got, a.pal.pane) {
			t.Errorf("strip at %v is %v, want the pane %v", pt, got, a.pal.pane)
		}
	}
}
