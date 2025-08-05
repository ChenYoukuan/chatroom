package process

import (
	"chatroom/common/message"
	"chatroom/client/utils"
	"encoding/json"
	"fmt"
	"net"
)

type UserProcess struct {
	Conn net.Conn
}

func (this *UserProcess) ServerProcessLogin(msg *message.Message) (err error) {
	//先从msg 中取出 msg.data 并直接反序列化成 LoginMessage
	var loginMsg message.LoginMessage
	err = json.Unmarshal([]byte(msg.Data), &loginMsg)

	if err != nil {
		fmt.Println("反序列化失败:", err)
		return err
	}

	fmt.Printf("用户登录请求: 用户ID=%d, 用户密码=%s\n", loginMsg.UserId, loginMsg.UserPwd)
	//这里可以添加登录验证逻辑
	var resmsg message.Message
	resmsg.Type = message.LoginResMessageType

	var loginResMsg message.LoginResMessage
	if loginMsg.UserId == 100 && loginMsg.UserPwd == "123456" {
		loginResMsg.Code = 200 // 登录成功
	} else {
		loginResMsg.Code = 500 // 登录失败
		loginResMsg.Error = "用户名或密码错误"
	}

	//将 loginResMsg 序列化为字符串
	data, err1 := json.Marshal(loginResMsg)
	if err1 != nil {
		fmt.Println("序列化失败:", err1)
		return err1
	}
	//将序列化后的数据赋值给 resmsg.Data
	resmsg.Data = string(data)

	//将 resmsg 序列化为字符串
	data, err = json.Marshal(resmsg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}
	//将数据包写入连接
	tf := utils.Transfer{
		Conn: this.Conn,
	}
	err = tf.WritePkg(data)
	// err = writePkg(conn, data)
	return err
}
