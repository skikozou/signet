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
			u.appendLog("usage: connect <addr>")
			return false
		}
		if err := u.node.Connect(args[0]); err != nil {
			u.appendLog(err.Error())
		}

	case "msg":
		if len(args) < 2 {
			u.appendLog("usage: msg <peer> <message>")
			return false
		}
		peer := args[0]
		msg := strings.Join(args[1:], " ")
		if err := u.node.Send(peer, msg); err != nil {
			u.appendLog(err.Error())
		}

	case "broadcast":
		if len(args) < 1 {
			u.appendLog("usage: broadcast <message>")
			return false
		}
		msg := strings.Join(args, " ")
		if err := u.node.Broadcast(msg); err != nil {
			u.appendLog(err.Error())
		}

	case "exit", "quit":
		return true

	default:
		u.appendShellf("unknown command: %s", cmd)
	}

	return false
}
