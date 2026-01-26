package main

import (
	"fmt"
	"net"
)

func main() {

	fmt.Println("Listening to 6380.......")

	l, err := net.Listen("tcp", ":6380")
	if err != nil {
		fmt.Println(err)

	}
	//COnnection Check || LISTEN
	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)

	}
	defer conn.Close()

	for {
		resp := NewResp(conn)
		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}

		_ = value

		writer := NewWriter(conn)
		writer.Write(Value{typ: "string", str: "OK"})
		fmt.Println(value)
		conn.Write([]byte("+OK\r\n"))
	}
}
