package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 全屏隐藏搜索栏 on: 网页全屏 keeps the stage search field (#1636), 全屏
// drops it, leaving 全屏 for 网页全屏 brings it back, and the search
// shortcut in 全屏 leaves for the top bar's field, as in 清屏.
func TestFullscreenHideSearchBar(t *testing.T) {
	t.Parallel()
	a, tt := commentedVideo(t)
	a.fsHideSearch = true
	wake := func() {
		tt.Frame()
		tt.Move(400, 300)
		tt.Move(410, 300)
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	a.toggleTheater()
	wake()
	if _, ok := tt.Access("搜索"); !ok || a.fullScreen() {
		t.Fatalf("网页全屏: search field %v, full screen %v; want the field, no full screen", ok, a.fullScreen())
	}
	a.toggleFullScreen()
	wake()
	if _, ok := tt.Access("搜索"); ok || !a.videoFull() {
		t.Fatalf("全屏: search field %v, video full %v; want no field in full screen", ok, a.videoFull())
	}
	if _, ok := tt.Access("退出网页全屏"); !ok {
		t.Fatal("全屏: the back button went with the search field")
	}
	a.toggleFullScreen()
	wake()
	if _, ok := tt.Access("搜索"); !ok || !a.theater || a.fullScreen() {
		t.Fatalf("back in 网页全屏: search field %v, theater %v, full screen %v", ok, a.theater, a.fullScreen())
	}
	a.toggleFullScreen()
	wake()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Type("猫猫")
	tt.Frame()
	if a.query != "猫猫" || a.theater || a.fullScreen() || !tt.Focused("搜索") {
		t.Fatalf("the shortcut in 全屏: query %q, theater %v, full screen %v, focused %v",
			a.query, a.theater, a.fullScreen(), tt.Focused("搜索"))
	}
}

// The switch is off on a first launch, and what it is set to is kept.
func TestFullscreenHideSearchSetting(t *testing.T) {
	t.Parallel()
	a := settingsApp(t, `{}`)
	if b, err := json.Marshal(a.current()); a.fsHideSearch || err != nil || strings.Contains(string(b), "fullscreenHideSearch") {
		t.Fatalf("first launch: %v, saves %s, %v", a.fsHideSearch, b, err)
	}
	tt := newTesterSized(a, 1100, 820)
	a.openSettings(settingsWatch)
	tt.Frame()
	clickScrolled(t, tt, "全屏隐藏搜索栏开关")
	b, err := json.Marshal(a.current())
	if err != nil {
		t.Fatal(err)
	}
	if !settingsApp(t, string(b)).fsHideSearch {
		t.Fatalf("not kept: %s", b)
	}
}
