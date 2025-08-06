package main

import (
	"chatroom/common/message"
	"chatroom/server/process"
	"chatroom/server/utils"
	"errors"
	"fmt"
	"net"
)

type Processor struct {
	Conn net.Conn
}

// 编写一个ServerProcessMessage函数
// 该函数专门处理登录请求
func (this *Processor) serverProcessMessage(msg *message.Message) (err error) {

	fmt.Println("serverProcessMessage() called, msg:", msg)

	switch msg.Type {
	//处理登录请求
	case message.LoginMessageType:
		//创建一个UserProcess实例
		up := &process.UserProcess{
			Conn: this.Conn,
		}
		err = up.ServerProcessLogin(msg)
	//处理注册
	case message.RegisterMessageType:
		up := &process.UserProcess{
			Conn: this.Conn,
		}
		err = up.ServerProcessRegister(msg)
	//处理群发消息
	case message.SmsMessageType:
	//处理未知消息
		smsProcess := &process.SmsProcess{}
		err = smsProcess.ServerProcessSms(msg)
	default:
		err = errors.New("未知消息类型")
	}

	return
}

func (this *Processor) process2() (err error) {
	for {
		//这里将读取数据包，直接封装成一个函数
		tf := &utils.Transfer{
			Conn: this.Conn,
		}
		var msg message.Message
		msg, err = tf.ReadPkg()
		if err != nil {
			fmt.Println("读取数据包失败:", err)
			return err
		}
		// 处理消息
		fmt.Println("接收到消息:", msg)
		err = this.serverProcessMessage(&msg)
		if err != nil {
			fmt.Println("处理消息失败:", err)
			return err
		}
	}
}
