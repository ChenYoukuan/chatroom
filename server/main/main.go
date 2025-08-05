package main

import (
	"fmt"
	"net"
)

func processConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("处理客户端连接...")
	processor := &Processor{
		Conn: conn,
	}
	err := processor.process2()
	if err != nil {
		fmt.Println("客户端和服务器端协程错误:", err)
		return
	}
}

func main() {

	fmt.Println("服务器在8080端口监听...")

	listen, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("监听失败:", err)
		return
	}

	defer listen.Close()
	fmt.Println("监听成功，等待客户端连接...")

	for {
		conn, err := listen.Accept()
		if err != nil {
			fmt.Println("连接失败:", err)
			continue
		}
		go processConnection(conn)
	}
}
