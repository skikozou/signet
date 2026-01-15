package netp2p

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Event struct {
	Type string
	Peer string
	Msg  string
}

type Node struct {
	addr   string
	conns  map[string]net.Conn
	mu     sync.Mutex
	Events chan Event
}

func New(addr string) *Node {
	return &Node{
		addr:   addr,
		conns:  make(map[string]net.Conn),
		Events: make(chan Event, 32),
	}
}

func (n *Node) Start() error {
	ln, err := net.Listen("tcp", n.addr)
	if err != nil {
		return err
	}

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				continue
			}
			peer := c.RemoteAddr().String()
			n.mu.Lock()
			n.conns[peer] = c
			n.mu.Unlock()

			n.Events <- Event{Type: "connect", Peer: peer}
			go n.handle(peer, c)
		}
	}()
	return nil
}

func (n *Node) Connect(addr string) error {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}

	n.mu.Lock()
	n.conns[addr] = c
	n.mu.Unlock()

	n.Events <- Event{
		Type: "connect",
		Peer: addr,
	}

	go n.handle(addr, c)
	return nil
}

func (n *Node) handle(peer string, c net.Conn) {
	defer func() {
		c.Close()
		n.mu.Lock()
		delete(n.conns, peer)
		n.mu.Unlock()
		n.Events <- Event{Type: "disconnect", Peer: peer}
	}()

	r := bufio.NewReader(c)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		n.Events <- Event{
			Type: "message",
			Peer: peer,
			Msg:  strings.TrimSpace(line),
		}
	}
}

func (n *Node) Send(peer, msg string) error {
	n.mu.Lock()
	conn, ok := n.conns[peer]
	n.mu.Unlock()

	if !ok {
		err := fmt.Errorf("peer not found: %s", peer)
		n.Events <- Event{
			Type: "error",
			Msg:  err.Error(),
		}
		return err
	}

	if _, err := conn.Write([]byte(msg + "\n")); err != nil {
		werr := fmt.Errorf("send failed: %s", peer)
		n.Events <- Event{
			Type: "error",
			Msg:  werr.Error(),
		}
		return werr
	}

	return nil
}

func (n *Node) Broadcast(msg string) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	var firstErr error

	for peer, conn := range n.conns {
		if _, err := conn.Write([]byte(msg + "\n")); err != nil {
			werr := fmt.Errorf("send failed: %s", peer)
			n.Events <- Event{
				Type: "error",
				Peer: peer,
				Msg:  werr.Error(),
			}
			if firstErr == nil {
				firstErr = werr
			}
		}
	}

	return firstErr
}

func (n *Node) Addr() string {
	return n.addr
}
