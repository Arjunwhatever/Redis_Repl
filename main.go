package main

import (
	"fmt"
	"io"
	"os"
	"net"
)

func main(){
	fmt.Println("Listening to 6380.......")

	l,err := net.Listen("tcp",":6380")
	if err != nil{
		fmt.Println(err)

	}
	//COnnection Check || LISTEN
	conn, err := l.Accept()
	if err != nil{
		fmt.Println(err)
	

	}
	defer conn.Close()

	for {
		buf := make([]byte, 1024)

		_,err := conn.Read(buf)
		if err != nil{
			if err == io.EOF{
				return
			}
			fmt.Println("Error from client", err.Error())
			return
			os.Exit(1)
	
		}
		conn.Write([]byte("+OK\r\n"))
	}
}