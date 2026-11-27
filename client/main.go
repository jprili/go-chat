package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:6666")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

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

