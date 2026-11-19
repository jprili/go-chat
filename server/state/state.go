package state

import (
	"net"
	"jprili/chat/server/tsm"
)

type State struct {
	myNick string
	conn net.Conn
	nicks *ThreadSafeMap
}

