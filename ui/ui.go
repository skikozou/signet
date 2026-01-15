package ui

import (
	netp2p "signet/net"
	"time"

	"github.com/gdamore/tcell/v2"
)

type UI struct {
	screen tcell.Screen
	node   *netp2p.Node

	startTime time.Time
	fps       int

	logs  []string
	shell []string
	peers map[string]struct{}

	input string
	quit  chan struct{}

	scrollPeers int
	scrollLog   int
	scrollSelf  int
	scrollShell int

	reverceScroll bool
}

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W &&
		y >= r.Y && y < r.Y+r.H
}

func (u *UI) scroll(cur int, btn tcell.ButtonMask) int {
	up := tcell.WheelUp
	down := tcell.WheelDown

	if u.reverceScroll {
		up, down = down, up
	}

	switch btn {
	case up:
		if cur > 0 {
			return cur - 1
		}
	case down:
		return cur + 1
	}
	return cur
}

func (u *UI) renderLoop() {
	ticker := time.NewTicker(time.Second / time.Duration(u.fps))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			u.screen.Clear()
			u.draw()
			u.screen.Show()

		case <-u.quit:
			return
		}
	}
}

func Run(node *netp2p.Node) error {
	s, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := s.Init(); err != nil {
		return err
	}
	defer s.Fini()

	ui := &UI{
		screen:    s,
		node:      node,
		startTime: time.Now(),
		fps:       30,
		peers:     make(map[string]struct{}),
		quit:      make(chan struct{}),
		reverceScroll: true,
	}

	go ui.renderLoop()
	go ui.eventLoop()

	s.EnableMouse()
	s.Clear()
	ui.draw()
	s.Show()

	for {
		ev := s.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventResize:
			s.Sync()
			s.Clear()
			ui.draw()
			s.Show()

		case *tcell.EventKey:
			if ev.Key() == tcell.KeyCtrlC {
				return nil
			}

			switch ev.Key() {
			case tcell.KeyEnter:
				if ui.handleCommand(ui.input) {
					return nil
				}
				ui.input = ""
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if len(ui.input) > 0 {
					ui.input = ui.input[:len(ui.input)-1]
				}
			default:
				if ev.Rune() != 0 {
					ui.input += string(ev.Rune())
				}
			}

			ui.draw()
			s.Show()

		case *tcell.EventMouse:
			x, y := ev.Position()
			btn := ev.Buttons()

			w, h := ui.screen.Size()
			peer, logv, self, shell := calcLayout(w, h)

			switch {
			case peer.Contains(x, y):
				ui.scrollPeers = ui.scroll(ui.scrollPeers, btn)
			case logv.Contains(x, y):
				ui.scrollLog = ui.scroll(ui.scrollLog, btn)
			case self.Contains(x, y):
				ui.scrollSelf = ui.scroll(ui.scrollSelf, btn)
			case shell.Contains(x, y):
				ui.scrollShell = ui.scroll(ui.scrollShell, btn)
			}

		}
	}
}
