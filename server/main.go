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
	"jprili/chat/server/state"
)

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
	status := state.NewState(conn, nicks)
	defer conn.Close()

	var toProcess string
	for scanner.Scan() {
		toProcess = fmt.Sprintf("%s", scanner.Text())
		log.Print(fmt.Sprintf("%v: %s", conn, toProcess))
		var result, err = processInput(status, toProcess)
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

func processInput(status *state.State, input string) (string, error) {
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
	result, err = route(command, preProc[1:], status)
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
	status *state.State,
) (result string, err error) {
	switch command {
		case "n":
			result, err = setNickname(status, args)
			return
		case "l":
			result, err = listNicknames(status)
			return
	}
	// check if nickname is set
	// in order to use the next commands
	if !status.IsNicknameSet() {
		return "", errors.New("set nickname first")
	}
	switch command {
		case "g":
			result, err = setGroup(status, args)
		case "d":
			result, err = setDefaultGroup(status, args)
		case "m":
			result, err = send(status, args)
		case "b":
			result, err = broadcast(status, args)
		default:
			err = errors.New("command not recognised")
	}
	return
}

// region HELPERS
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

func decomposeRecipients(status *state.State, recps []string) []string { 
	var ret []string
	for _, r := range recps {
		if members, found := status.Groups[r]; 
			(r == "" || isValidGroupname(r)) && found {
			for _, m := range members {
				if m != status.MyNick && !slices.Contains(ret, m) {
					ret = append(ret, m)
				}
			}
		} else if 
			r != status.MyNick && isValidNickname(r) && !slices.Contains(ret, r) {
			ret = append(ret, r)
		}
	}
	return ret
}
// endregion 

// region HANDLERS
func setNickname(status *state.State, args []string) (string, error) {
	if len(args) < 1 {
		return "", errors.New("no name provided")
	}
	toSet := args[0]
	if !isValidNickname(toSet) {
		return "", 
			errors.New(fmt.Sprintf("invalid nickname %s", toSet))
	}
	err := tsm.Set(status.Nicks, toSet, status.Conn)
	status.MyNick = toSet
	if err != nil {
		return "", err
	}
	return "Nickname set", nil
}

func listNicknames(status *state.State) (string, error) {
	m := tsm.GetContents(status.Nicks)
	ret := make([]string, 0)
	for key, _ := range m {
		ret = append(ret, key)
	}
	return strings.Join(ret, "\n"), nil
}

func setGroup(status *state.State, args []string) (string, error) {
	if len(args) < 2 {
		return "", errors.New("argument count must be at least 2")
	}
	toSet := args[0]
	if !isValidGroupname(toSet) && toSet != "" {
		return "", errors.New(fmt.Sprintf("invalid group name %s", toSet))
	}
	members := decomposeRecipients(status, strings.Split(args[1], ","))
	status.Groups[toSet] = members
	return fmt.Sprintf("group %s set", toSet), nil
} 

func setDefaultGroup(status *state.State, args []string) (string, error) {
	if len(args) < 1 {
		return "", errors.New("missing members")
	}
	setGroup(status, append([]string{""}, args...))
	return "default group set", nil
}

func send(status *state.State, args []string) (string, error) {
	if len(args) < 1 {
		return "", errors.New("no recipients")
	}
	if len(args) < 2 {
		return "", errors.New("no message")
	}
	recipients := decomposeRecipients(
		status, strings.Split(args[0], ","),
	)
	n := tsm.GetContents(status.Nicks)
	for _, r := range recipients {
		if to, found := n[r]; found {
			me, _ := tsm.WhoIs(status.Nicks, status.Conn)
			fmt.Fprintf(to, "%s: %s\n", me, strings.Join(args[1:], " "))
		}
	}
	return fmt.Sprintf("message sent to %s", args[0]), nil
}

func broadcast(status *state.State, args []string) (string, error) {
	if len(args) < 1 {
		return "", errors.New("no message")
	}
	send(status, append([]string{""}, args...))
	return "message broadcasted", nil
}
// endregion
