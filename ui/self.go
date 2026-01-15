package ui

import (
	"fmt"
	"time"
)

func (u *UI) selfInfoLines() []string {
	ip, port := splitAddr(u.node.Addr())

	uptime := time.Since(u.startTime).Truncate(time.Second)

	return []string{
		fmt.Sprintf("IP      : %s", ip),
		fmt.Sprintf("Port    : %s", port),
		fmt.Sprintf("Uptime  : %s", uptime),
	}
}
