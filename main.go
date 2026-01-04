package main

import "net"

func main() {
	var err error
	conn, err := net.Dial("tcp", "localhost:5001")
	if err != nil {
		return
	}
	defer conn.Close()
}
