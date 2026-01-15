package ui

import (
	"fmt"
)

func (u *UI) eventLoop() {
	for ev := range u.node.Events {
		switch ev.Type {

		case "connect":
			u.peers[ev.Peer] = struct{}{}
			u.appendLogf("[connect] %s", ev.Peer)

		case "disconnect":
			delete(u.peers, ev.Peer)
			u.appendLogf("[disconnect] %s", ev.Peer)

		case "message":
			u.appendLogf("[msg] %s: %s", ev.Peer, ev.Msg)

		case "error":
			u.appendLogf("[error] %s", ev.Msg)
		}
	}
}

func (u *UI) appendLog(s string) {
	u.logs = append(u.logs, s)
	if len(u.logs) > 200 {
		u.logs = u.logs[len(u.logs)-200:]
	}
}

func (u *UI) appendLogf(format string, args ...any) {
	u.appendLog(fmt.Sprintf(format, args...))
}

func (u *UI) appendShell(s string) {
	u.shell = append(u.shell, s)
	if len(u.shell) > 100 {
		u.shell = u.shell[len(u.shell)-100:]
	}
}

func (u *UI) appendShellf(format string, args ...any) {
	u.appendShell(fmt.Sprintf(format, args...))
}
