package process

import (
	"chatroom/common/message"
	"chatroom/client/utils"
	"chatroom/server/model"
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
	// if loginMsg.UserId == 100 && loginMsg.UserPwd == "123456" {
	// 	loginResMsg.Code = 200 // 登录成功
	// } else {
	// 	loginResMsg.Code = 500 // 登录失败
	// 	loginResMsg.Error = "用户名或密码错误"
	// }

	//需要到redis中查询用户是否存在
	user, err := model.MyUserDao.Login(loginMsg.UserId, loginMsg.UserPwd)

	fmt.Println("登录验证结果:", user, err)

	if err != nil {
		if err == model.ERROR_USER_NOT_EXISTS {
			fmt.Println("用户不存在")
			loginResMsg.Code = 500
			loginResMsg.Error = err.Error()
		}else if err == model.ERROR_USER_PWD {
			fmt.Println("密码错误")
			loginResMsg.Code = 403
			loginResMsg.Error = err.Error()
		}else {
			fmt.Println("登录验证失败:", err)
			loginResMsg.Code = 505
			loginResMsg.Error = "服务器内部错误"
		}
	}else {
		loginResMsg.Code = 200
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


func (this *UserProcess) ServerProcessRegister(msg *message.Message) (err error) {
	//先从msg 中取出 msg.data 并直接反序列化成 RegisterMessage
	var registerMsg message.RegisterMessage
	err = json.Unmarshal([]byte(msg.Data), &registerMsg)	
	if err != nil {
		fmt.Println("反序列化失败:", err)
		return err
	}
	
	fmt.Println("=====")
	fmt.Println(registerMsg)

	//构造返回信息	
	var resmsg message.Message
	resmsg.Type = message.RegisterResMessageType	
	
	var registerResMsg message.RegisterResMessage		

	//需要到redis中查询用户是否存在
	err = model.MyUserDao.Register(&registerMsg.User)
	if err != nil {
		if err == model.ERROR_USER_EXISTS {
			fmt.Println("用户已存在")
			registerResMsg.Code = 505
			registerResMsg.Error = err.Error()
		}else {
			fmt.Println("注册失败:", err)
			registerResMsg.Code = 506
			registerResMsg.Error = "服务器内部错误"
		}
	} else {
		registerResMsg.Code = 200 // 注册成功
	}

	//将 registerResMsg 序列化为字符串
	data, err := json.Marshal(registerResMsg)	
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}

	//将序列化后的数据赋值给 resmsg.Data
	resmsg.Data = string(data)
	
	//将数据包写入连接
	tf := utils.Transfer{
		Conn: this.Conn,
	}
	//将 resmsg 序列化为字符串
	data, err = json.Marshal(resmsg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}
	//将数据包写入连接
	err = tf.WritePkg(data)
	return err
}

