package tsm

import (
	"net"
	"sync"
	"errors"
)

/**
* a concurrent safe map
*/
type ThreadSafeMap struct {
	contents map[string]net.Conn // kv pairs: nickname -> connection
	mutex    sync.Mutex          // mutex lock for the map
}

func NewThreadSafeMap() *ThreadSafeMap {
	t := new(ThreadSafeMap)
	t.contents = make(map[string]net.Conn)
	return t
}

func GetContents(tsm *ThreadSafeMap) map[string]net.Conn {
	var ret map[string]net.Conn
	tsm.mutex.Lock()
	ret = tsm.contents
	tsm.mutex.Unlock()
	return ret
}

func Get(tsm *ThreadSafeMap, key string) (value net.Conn, found bool) {
	tsm.mutex.Lock()
	value, found = tsm.contents[key]
	tsm.mutex.Unlock()
	return
} 

func Set(tsm *ThreadSafeMap, key string, value net.Conn) (err error) {
	tsm.mutex.Lock()
	if _, found := tsm.contents[key]; !found {
		if result, connInMap := whoIsUnsafe(tsm, value); connInMap {
			delete(tsm.contents, result)
		}
		tsm.contents[key] = value
		err = nil
	} else {
		err = errors.New("already in use")
	}
	tsm.mutex.Unlock()
	return
}

func whoIsUnsafe(tsm *ThreadSafeMap, value net.Conn) (result string, found bool) {
	for k, v := range tsm.contents {
		if v == value {
			result = k
			found = true
			return
		} 
	}
	result = ""
	found = false
	return 
}

func WhoIs(tsm *ThreadSafeMap, value net.Conn) (result string, found bool) {
	tsm.mutex.Lock()
	result, found = whoIsUnsafe(tsm, value)
	tsm.mutex.Unlock()
	return 
}

func DeleteByVal(tsm *ThreadSafeMap, value net.Conn) {
	tsm.mutex.Lock()
	for k, v := range tsm.contents {
		if v == value {
			delete(tsm.contents, k)
			break
		} 
	}
	tsm.mutex.Unlock()
}

func IsValInMap(tsm *ThreadSafeMap, value net.Conn) (result bool) {
	tsm.mutex.Lock()
	for _, v := range tsm.contents {
		if v == value {
			result = true
		} 
	}
	tsm.mutex.Unlock()
	return 
}

