package ui

import "github.com/gdamore/tcell/v2"

type Rect struct {
	X, Y int
	W, H int
}

func calcLayout(w, h int) (Rect, Rect, Rect, Rect) {
	topH := h * 7 / 10
	botH := h - topH

	leftW := w * 3 / 10
	rightW := w - leftW

	peerList := Rect{0, 0, leftW, topH}          // 左上
	mainLog := Rect{leftW, 0, rightW, topH}      // 右上
	selfInfo := Rect{0, topH, leftW, botH}       // 左下
	shell := Rect{leftW, topH, rightW, botH}     // 右下

	return peerList, mainLog, selfInfo, shell
}

func drawBox(s tcell.Screen, r Rect, title string) {
	style := tcell.StyleDefault.Foreground(tcell.ColorWhite)

	for x := r.X; x < r.X+r.W; x++ {
		s.SetContent(x, r.Y, tcell.RuneHLine, nil, style)
		s.SetContent(x, r.Y+r.H-1, tcell.RuneHLine, nil, style)
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		s.SetContent(r.X, y, tcell.RuneVLine, nil, style)
		s.SetContent(r.X+r.W-1, y, tcell.RuneVLine, nil, style)
	}

	s.SetContent(r.X, r.Y, tcell.RuneULCorner, nil, style)
	s.SetContent(r.X+r.W-1, r.Y, tcell.RuneURCorner, nil, style)
	s.SetContent(r.X, r.Y+r.H-1, tcell.RuneLLCorner, nil, style)
	s.SetContent(r.X+r.W-1, r.Y+r.H-1, tcell.RuneLRCorner, nil, style)

	for i, ch := range title {
		if i+2 >= r.W {
			break
		}
		s.SetContent(r.X+2+i, r.Y, ch, nil, style)
	}
}

func DrawLayout(s tcell.Screen) {
	w, h := s.Size()
	peer, logv, self, shell := calcLayout(w, h)

	drawBox(s, peer, " Peers ")
	drawBox(s, logv, " Log ")
	drawBox(s, self, " Self ")
	drawBox(s, shell, " Shell ")
}
