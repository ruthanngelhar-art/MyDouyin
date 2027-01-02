package app

import (
	"slices"
	"testing"
)

// The row a video is in, as the grid lays it out: plain, after lead empty
// cells, beside 精选's big card, and one to a row.
func TestGridRowFor(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pos, cols, side, lead int
		hasBig                bool
		row                   int
	}{
		{0, 4, 0, 0, false, 0}, {7, 4, 0, 0, false, 1}, {8, 4, 0, 0, false, 2},
		{0, 4, 0, 2, false, 0}, {2, 4, 0, 2, false, 1}, {6, 4, 0, 2, false, 2},
		{0, 6, 3, 0, true, 0}, {6, 6, 3, 0, true, 0}, {7, 6, 3, 0, true, 1},
		{12, 6, 3, 0, true, 1}, {13, 6, 3, 0, true, 2},
		{5, 1, 0, 0, false, 5},
	} {
		if row := gridRowFor(tc.pos, tc.cols, tc.side, tc.lead, tc.hasBig); row != tc.row {
			t.Errorf("%+v: row %d, want %d", tc, row, tc.row)
		}
	}
}

// Back from a grid page's video, stepped far from the card clicked, the
// covers come back scrolled to the video just watched, marked 刚刚看过.
func TestGridRevealWatched(t *testing.T) {
	t.Parallel()
	a, tt := feedApp(t, 60)
	p := a.feed
	a.setFeedGrid(true)
	tt.Frame()
	if tt.HasText("刚刚看过") {
		t.Fatalf("switching to covers marked a card: %q", tt.Texts())
	}
	if err := tt.Click("推荐视频1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	p.idx = 40 // stepped on through 推荐, screens from the card clicked
	tt.Frame()
	a.back()
	tt.Frame()
	tt.Frame()
	if p.plays() || !tt.HasText("推荐视频40") || !tt.HasText("刚刚看过") {
		t.Fatalf("back: plays %v, watched card %v, mark %v; texts %q",
			p.plays(), tt.HasText("推荐视频40"), tt.HasText("刚刚看过"), tt.Texts())
	}
	if tt.HasText("推荐视频1") {
		t.Fatalf("back: the grid stayed where the card was clicked: %q", tt.Texts())
	}
	// Playing another card takes the mark away.
	if err := tt.Click("推荐视频40"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.back()
	tt.Frame()
	if !tt.HasText("刚刚看过") || p.gridWatched != "v40" {
		t.Fatalf("back again: mark %v, gridWatched %q", tt.HasText("刚刚看过"), p.gridWatched)
	}
}

// A video still in view when the covers come back does not move the grid.
func TestGridRevealWatchedInView(t *testing.T) {
	t.Parallel()
	a, tt := feedApp(t, 60)
	p := a.feed
	a.setFeedGrid(true)
	tt.Frame()
	first, last := p.gridList.Visible()
	a.play(p, 1)
	p.idx = 2
	tt.Frame()
	a.back()
	tt.Frame()
	tt.Frame()
	if f, l := p.gridList.Visible(); f != first || l != last {
		t.Fatalf("visible rows %d-%d, want the %d-%d left", f, l, first, last)
	}
	if !tt.HasText("刚刚看过") {
		t.Fatalf("no mark: %q", tt.Texts())
	}
}

// 精选's big card layout reveals by its own rows, and a video pruned from
// the list before the covers lay out is left alone.
func TestGridRevealWatchedPicksAndPruned(t *testing.T) {
	t.Parallel()
	a := picksApp(60)
	tt := newTesterSized(a, 1600, 900)
	tt.Frame()
	a.play(a.picks, 1)
	a.picks.idx = 40
	tt.Frame()
	a.back()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("精选视频40") || !tt.HasText("刚刚看过") {
		t.Fatalf("精选 back: card %v, mark %v; texts %q",
			tt.HasText("精选视频40"), tt.HasText("刚刚看过"), tt.Texts())
	}

	b, bt := feedApp(t, 60)
	p := b.feed
	b.setFeedGrid(true)
	bt.Frame()
	b.play(p, 1)
	p.idx = 40
	bt.Frame()
	b.back()
	p.list = slices.Delete(p.list, 40, 41) // filtered out before the covers lay out
	bt.Frame()
	bt.Frame()
	if p.plays() || bt.HasText("刚刚看过") {
		t.Fatalf("pruned: plays %v, mark %v; texts %q", p.plays(), bt.HasText("刚刚看过"), bt.Texts())
	}
}
