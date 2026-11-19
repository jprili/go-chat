package state

import (
	"net"
	"jprili/chat/server/tsm"
)

type State struct {
	MyNick string
	Conn net.Conn
	Nicks *tsm.ThreadSafeMap
	Groups map[string]([]string)
}

func NewState(conn net.Conn, nicks *tsm.ThreadSafeMap) *State {
	s := new(State)
	s.Conn = conn
	s.Nicks = nicks
	s.Groups = make(map[string]([]string))

	return s
}

func (s *State) IsNicknameSet() bool {
	return tsm.IsValInMap(s.Nicks, s.Conn)
}


