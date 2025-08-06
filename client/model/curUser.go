package model

import(
	"net"
	"chatroom/common/message"
)

type CurUser struct {
	Conn net.Conn //当前用户的连接
	message.User //当前用户的信息
}