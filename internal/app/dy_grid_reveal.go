package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// Returning from a grid page's video to its covers lands on the video just
// watched, which stepping on through the list may have left screens away
// from where its card was clicked: the grid scrolls it into view, marked
// 刚刚看过 as an author's page marks the video it was opened from (#1390).

// noteGridReturn notes p's playing video for revealGridWatched, as the
// covers come back; watched also marks it 刚刚看过, as leaving a video for
// the covers does, where switching the stream to covers only locates it.
func (p *page) noteGridReturn(watched bool) {
	if p.idx >= 0 && p.idx < len(p.list) && p.list[p.idx] != nil {
		p.gridShow = p.list[p.idx].v.ID
		if watched {
			p.gridWatched = p.list[p.idx].v.ID
		}
	}
}

// revealGridWatched brings the video noteGridReturn noted into view, once,
// as the grid is laid out: only then are its columns, 精选's big card and
// the list's own search filter known, which say which row the video is in.
// A row already in view stays where it is; a video filtered or pruned out
// of the list since is simply not shown.
func (p *page) revealGridWatched(cols, side, lead int, hasBig bool, rows int) {
	id := p.gridShow
	if id == "" {
		return
	}
	p.gridShow = ""
	idx := p.workAt(id)
	if idx < 0 || rows <= 0 {
		return
	}
	pos := idx
	if !hasBig && p.find.hits != nil {
		if pos = slices.Index(p.find.hits, idx); pos < 0 {
			return
		}
	}
	row := min(gridRowFor(pos, cols, side, lead, hasBig), rows-1)
	if first, last := p.gridList.Visible(); last >= first && row >= first && row <= last {
		return
	}
	p.gridList.ScrollTo(row, ui.Center)
}

// gridRowFor is the grid row holding the video at pos in the list as shown:
// one to a row in a search's single column, 精选's big card and the cards
// beside it in the first row, else cols to a row after lead empty cells.
func gridRowFor(pos, cols, side, lead int, hasBig bool) int {
	switch {
	case cols <= 1:
		return pos
	case hasBig && pos <= 2*side:
		return 0
	case hasBig:
		return 1 + (pos-1-2*side)/cols
	default:
		return (pos + lead) / cols
	}
}
