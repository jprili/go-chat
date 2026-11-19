package state

import (
	"net"
	"jprili/chat/server/tsm"
)

/**
* state of the proxy
*/
type State struct {
	MyNick string                // current nickname set
	Conn net.Conn                // connection to client
	Nicks *tsm.ThreadSafeMap     // nicknames (see tsm)
	Groups map[string]([]string) // list of current groups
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


