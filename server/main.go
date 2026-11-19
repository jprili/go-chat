package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"slices"
	"errors"
	"regexp"
	"jprili/chat/server/tsm"
)

/** Groups map */
type Groups map[string]([]string)

func main() {
	listen, err := net.Listen("tcp", ":6666")
	if err != nil {
		log.Fatal(err)
	}
	defer listen.Close()
	nicknames := tsm.NewThreadSafeMap()
	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Fatal(err)
		}
		log.Print(fmt.Sprintf("%v connected", conn))

		// create separate connection thread
		go handleConnection(conn, nicknames)
	}
}

func handleConnection(conn net.Conn, nicks *tsm.ThreadSafeMap) {
	scanner := bufio.NewScanner(conn)
	groups := make(Groups)
	defer conn.Close()

	var toProcess string
	for scanner.Scan() {
		toProcess = fmt.Sprintf("%s", scanner.Text())
		log.Print(fmt.Sprintf("%v: %s", conn, toProcess))
		var result, err = processInput(
			nicks, &groups, conn, toProcess,
		)
		if err != nil {
			log.Print(fmt.Sprintf("%v error: %s", conn, err))
		} else {
			log.Print(fmt.Sprintf("%v: %s", conn, result))
		}
		fmt.Fprintf(conn, "%s\n", result) // send to connection
	}

	// on disconnect
	tsm.DeleteByVal(nicks, conn)
	log.Print(fmt.Sprintf("%v disconnected", conn))
}

func processInput(
	nicks *tsm.ThreadSafeMap, 
	groups *Groups,
	from net.Conn, 
	input string,
) (string, error) {
	// trim and split args
	preProc := strings.Split(strings.TrimSpace(input), " ")
	// take first arg, take first char, lowercase
	// []string -> string, error
	command, err := parse(preProc)
	if err != nil { 
		return fmt.Sprintf("Error parsing command: %s", err), err
	}

	// process commands
	var result string
	result, err = route(
		command, preProc[1:], from, nicks, groups,
	)
	if err != nil { 
	  return fmt.Sprintf("Error: %s", err), err
	}
	return result, nil
}

/** validate command */
func parse(input []string) (string, error) {
	if len(input) < 1 { return "", 	errors.New("empty command") }
	if len(input[0]) < 2 || !strings.HasPrefix(input[0], "/") {
		return "", errors.New(
			fmt.Sprintf("invalid command: %s", input[0]),
		)
	}
	command := strings.ToLower(input[0][1:2])
	return command, nil
}

func route(
	command string, 
	args []string,  
	conn net.Conn,
	nicks *tsm.ThreadSafeMap,
	groups *Groups,
) (result string, err error) {
	switch command {
		case "n":
			result, err = setNickname(conn, nicks, args)
			return
		case "l":
			result, err = listNicknames(nicks)
			return
	}
	// check if nickname is set
	// in order to use the next commands
	if !isNicknameSet(nicks, conn) {
		return "", errors.New("set nickname first")
	}
	switch command {
		case "g":
			result, err = setGroup(groups, args)
		case "d":
			result, err = setDefaultGroup(groups, args)
		case "m":
			result, err = send(conn, groups, nicks, args)
		case "b":
			result, err = broadcast(conn, groups, nicks, args)
		default:
			err = errors.New("command not recognised")
	}
	return
}

// region NAME VALIDATION
func isValidNameLength(name string) bool {
	return len(name) <= 20
}

func isValidNickname(name string) bool {
	ret, _ := regexp.MatchString(
		"^[a-z][_a-z0-9]*$", name,
	)
	return isValidNameLength(name) && ret
}

func isValidGroupname(name string) bool {
	ret, _ := regexp.MatchString(
		"^[A-Z][_a-z0-9]*$", name,
	)
	return isValidNameLength(name) && ret
}
// endregion 

func setNickname(
	conn net.Conn,
	nicks *tsm.ThreadSafeMap, 
	args []string,
) (string, error) {
	if len(args) < 1 {
		return "", errors.New("no name provided")
	}
	toSet := args[0]
	if !isValidNickname(toSet) {
		return "", 
			errors.New(fmt.Sprintf("invalid nickname %s", toSet))
	}
	err := tsm.Set(nicks, toSet, conn)
	if err != nil {
		return "", err
	}
	return "Nickname set", nil
}

func listNicknames(nicks *tsm.ThreadSafeMap) (string, error) {
	m := tsm.GetContents(nicks)
	ret := make([]string, 0)
	for key, _ := range m {
		ret = append(ret, key)
	}
	return strings.Join(ret, "\n"), nil
}

func isNicknameSet(nicks *tsm.ThreadSafeMap, conn net.Conn) bool {
	return tsm.IsValInMap(nicks, conn)
}

func decomposeRecipients(groups *Groups, recps []string) []string {
	var ret []string
	for _, r := range recps {
		if members, found := (*groups)[r]; 
			(isValidGroupname(r) || r == "_default") && found {
			for _, m := range members {
				if !slices.Contains(ret, m) {
					ret = append(ret, m)
				}
			}
		} else if isValidNickname(r) && !slices.Contains(ret, r) {
			ret = append(ret, r)
		}
	}
	return ret
}

func setGroup(groups *Groups, args []string) (string, error) {
	if len(args) < 2 {
		return "", errors.New("argument count must be at least 2")
	}
	toSet := args[0]
	if !isValidGroupname(toSet) && toSet != "_default" {
		return "", errors.New(fmt.Sprintf("invalid group name %s", toSet))
	}
	members := decomposeRecipients(groups, strings.Split(args[1], ","))
	(*groups)[toSet] = members
	return fmt.Sprintf("group %s set", toSet), nil
} 

func setDefaultGroup(groups *Groups, args []string) (string, error) {
	if len(args) < 1 {
		return "", errors.New("missing members")
	}
	setGroup(groups, append([]string{"_default"}, args...))
	return "default group set", nil
}

func send(
	conn net.Conn, 
	groups *Groups, 
	nicks *tsm.ThreadSafeMap, 
	args []string,
) (string, error) {
	if len(args) < 1 {
		return "", errors.New("no recipients")
	}
	if len(args) < 2 {
		return "", errors.New("no message")
	}
	recipients := decomposeRecipients(
		groups, strings.Split(args[0], ","),
	)
	n := tsm.GetContents(nicks)
	for _, r := range recipients {
		if to, found := n[r]; found {
			me, _ := tsm.WhoIs(nicks, conn)
			fmt.Fprintf(to, "%s: %s\n", me, strings.Join(args[1:], " "))
		}
	}
	return fmt.Sprintf("message sent to %s", args[0]), nil
}

func broadcast(
	conn net.Conn, 
	groups *Groups, 
	nicks *tsm.ThreadSafeMap, 
	args []string,
) (string, error) {
	if len(args) < 1 {
		return "", errors.New("no message")
	}
	send(conn, groups, nicks, append([]string{"_default"}, args...))
	return "message broadcasted", nil
}
