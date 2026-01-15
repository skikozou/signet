package ui

import "strings"

func (u *UI) handleCommand(line string) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return false
	}

	cmd := fields[0]
	args := fields[1:]

	switch cmd {

	case "help":
		u.appendShell("commands:")
		u.appendShell("help                 show this help")
		u.appendShell("connect <addr>       connect to peer")
		u.appendShell("msg <peer> <message> send message to peer")
		u.appendShell("broadcast <message>  send message to all peers")
		u.appendShell("exit, quit           quit")
		u.appendShell("")

	case "connect":
		if len(args) != 1 {
			u.appendShell("usage: connect <addr>") // Shell
			return false
		}
		if err := u.node.Connect(args[0]); err != nil {
			u.appendShell(err.Error()) // Shell
		}

	case "msg":
		if len(args) < 2 {
			u.appendShell("usage: msg u003cpeeru003e u003cmessageu003e") // Shell
			return false
		}
		peer := args[0]
		msg := strings.Join(args[1:], " ")
		if err := u.node.Send(peer, msg); err != nil {
			u.appendShell(err.Error()) // Shell
		} else {
			u.appendShellf("[sent to %s] %s", peer, msg)
		}

	case "broadcast":
		if len(args) < 1 {
			u.appendShell("usage: broadcast <message>") // Shell
			return false
		}
		msg := strings.Join(args, " ")
		if err := u.node.Broadcast(msg); err != nil {
			u.appendShell(err.Error()) // Shell
		} else {
			u.appendShellf("[broadcast] %s", msg)
		}

	case "exit", "quit":
		return true

	default:
		u.appendShellf("unknown command: %s", cmd)
	}

	return false
}
