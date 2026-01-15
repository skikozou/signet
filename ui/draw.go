package ui

import "github.com/gdamore/tcell/v2"

func (u *UI) draw() {
	w, h := u.screen.Size()
	peer, logv, self, shell := calcLayout(w, h)

	u.screen.Clear()
	drawBox(u.screen, peer, " Peers ")
	drawBox(u.screen, logv, " Log ")
	drawBox(u.screen, self, " Self ")
	drawBox(u.screen, shell, " Shell ")

	drawList(u.screen, peer, keys(u.peers), u.scrollPeers)
	drawList(u.screen, logv, u.logs, u.scrollLog)
	drawList(u.screen, self, u.selfInfoLines(), 0)

	// ↓ Shell 出力用（入力行を除外）
	shellOut := shell
	shellOut.H-- // 下 1 行を予約
	drawList(u.screen, shellOut, u.shell, u.scrollShell)

	// ↓ 入力行は最下段に固定
	drawText(u.screen, shell, "> "+u.input)

	u.screen.Show()
}

func drawList(s tcell.Screen, r Rect, lines []string, scroll int) {
	visible := r.H - 2
	if visible <= 0 {
		return
	}

	start := len(lines) - visible - scroll
	if start < 0 {
		start = 0
	}

	end := start + visible
	if end > len(lines) {
		end = len(lines)
	}

	y := r.Y + 1
	for _, l := range lines[start:end] {
		for i, ch := range l {
			if r.X+1+i >= r.X+r.W-1 {
				break
			}
			s.SetContent(r.X+1+i, y, ch, nil, tcell.StyleDefault)
		}
		y++
	}
}

func drawText(s tcell.Screen, r Rect, text string) {
	y := r.Y + r.H - 2
	for i, ch := range text {
		if r.X+1+i >= r.X+r.W-1 {
			break
		}
		s.SetContent(r.X+1+i, y, ch, nil, tcell.StyleDefault)
	}
}

func keys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
