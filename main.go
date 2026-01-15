package main

import (
	"os"

	"signet/internal"
	netp2p "signet/net"
	"signet/ui"

	"github.com/sirupsen/logrus"
)

func main() {
	logger.Init()

	if len(os.Args) != 2 {
		logrus.Error("usage: signet :port")
		os.Exit(1)
	}

	node := netp2p.New(os.Args[1])
	if err := node.Start(); err != nil {
		logrus.Error(err)
		os.Exit(1)
	}

	if err := ui.Run(node); err != nil {
		logrus.Error(err)
		os.Exit(1)
	}
}
