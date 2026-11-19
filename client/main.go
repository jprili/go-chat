package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
)

type Locker struct {
	mutex sync.Mutex
	canReceive, canSend *sync.Cond
}

func newLocker() *Locker {
	l := new(Locker)
	l.canReceive = sync.NewCond(&l.mutex)
	l.canSend = sync.NewCond(&l.mutex)
	return l
}

func (l *Locker) lock() {
	l.mutex.Lock()
}

func (l *Locker) unlock() {
	l.mutex.Unlock()
}

func main() {
	conn, err := net.Dial("tcp", "localhost:6666")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// locker := newLocker()

	stdinScanner := bufio.NewScanner(os.Stdin)
	connScanner := bufio.NewScanner(conn)

	// RECV
	go func() {
		for {
			if !connScanner.Scan() {
				break
			}
			fmt.Printf("%s\n", connScanner.Text())
		}
	}()

	// SEND
	for {
		if !stdinScanner.Scan() {
			break
		}
		fmt.Fprintf(conn, "%s\n", stdinScanner.Text())
	}
}

