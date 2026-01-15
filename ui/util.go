package ui

import "strings"

func splitAddr(addr string) (ip, port string) {
	if strings.HasPrefix(addr, ":") {
		return "0.0.0.0", addr[1:]
	}

	parts := strings.Split(addr, ":")
	if len(parts) == 2 {
		return parts[0], parts[1]
	}

	return addr, "?"
}
