package process

import (
	"chatroom/client/utils"
	"chatroom/common/message"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
)

type UserProcess struct {
}

func (u *UserProcess) Register(userId int, userPwd, userName string) (err error) {
	// 连接服务器
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("连接服务器失败:", err)
		// 连接失败，返回错误
		return err
	}

	defer conn.Close()

	var msg message.Message
	msg.Type = message.RegisterMessageType

	//构造一个LoginMessage 结构体
	var registerMessage message.RegisterMessage
	registerMessage.User.UserId = userId
	registerMessage.User.UserPwd = userPwd
	registerMessage.User.UserName = userName

	data, err := json.Marshal(registerMessage)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}

	//将registerMessage序列化为字符串
	msg.Data = string(data)
	//将message序列化为字符串
	data, err = json.Marshal(msg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}

	tf := &utils.Transfer{
		Conn: conn,
	}

	// 发送数据给服务器端
	err = tf.WritePkg(data)
	if err != nil {
		fmt.Println("发送数据包失败:", err)
		return err
	}

	msg, err = tf.ReadPkg()
	if err != nil {
		fmt.Println("读取服务器返回的消息失败:", err)
		return err
	}
	fmt.Println(msg)
	//将 msg 的data部分，反序列化
	var regResMsg message.RegisterResMessage
	err = json.Unmarshal([]byte(msg.Data), &regResMsg)

	fmt.Println("服务器返回的注册结果:", regResMsg)

	if regResMsg.Code == 200 {
		fmt.Println("注册成功")
		fmt.Println("请登录")
	} else {
		fmt.Println("注册失败:", regResMsg.Error)
		return fmt.Errorf("注册失败: %s", regResMsg.Error)
	}

	return nil
}

func (u *UserProcess) Login(userId int, userPwd string) (err error) {
	// 连接服务器
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("连接服务器失败:", err)
		// 连接失败，返回错误
		return err
	}

	defer conn.Close()

	var msg message.Message
	msg.Type = message.LoginMessageType

	//构造一个LoginMessage 结构体
	var loginMessage message.LoginMessage
	loginMessage.UserId = userId
	loginMessage.UserPwd = userPwd

	//将loginMessage序列化为字符串
	data, err := json.Marshal(loginMessage)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}

	//将序列化后的数据赋值给message.Data
	msg.Data = string(data)

	//将message序列化为字符串
	data, err = json.Marshal(msg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}

	var pkgLen uint32 = uint32(len(data))
	//将数据包长度转换为字节切片
	pkgLenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(pkgLenBytes, pkgLen)

	//将数据包长度发送给服务器
	_, err = conn.Write(pkgLenBytes)
	if err != nil {
		fmt.Println("发送数据包长度失败:", err)
		return err
	}

	fmt.Printf("客户端，发送消息包长度=%d, 内容=%s\n", pkgLen, string(data))

	//将序列化后的数据发送给服务器
	_, err = conn.Write(data)
	if err != nil {
		fmt.Println("发送失败:", err)
		return err
	}

	//这里还需要处理服务器端返回的消息
	// msg, err = readPkg(conn)
	tf := &utils.Transfer{
		Conn: conn,
	}
	msg, err = tf.ReadPkg()
	if err != nil {
		fmt.Println(err)
		return
	}

	//将 msg 的data部分，反序列化
	var loginMsg message.LoginResMessage
	err = json.Unmarshal([]byte(msg.Data), &loginMsg)

	if loginMsg.Code == 200 {

		curUser.Conn = conn //将当前用户的连接赋值给curUser
		curUser.UserId = userId
		curUser.UserStatus = message.UserOnline // 设置当前用户状态为在线

		fmt.Println("登录成功")
		fmt.Println("在线用户列表:", loginMsg.UsersId)
		for _, id := range loginMsg.UsersId {
			if id != userId {
				fmt.Printf("用户ID: %d\n", id)
				user := &message.User{
					UserId:   id,
					UserStatus: message.UserOnline,
				}
				onlineUsers[id] = user	
			}
		}
		// 登录成功后，可以在这里处理登录成功后的逻辑，比如显示菜单
		// 这里可以调用 ShowMenu() 函数来显示登录成功后的界面

		go ProcessServerMsg(conn)

		for {
			ShowMenu()
		}

	} else {
		fmt.Println("登录失败:", loginMsg.Error)
		return fmt.Errorf("登录失败: %s", loginMsg.Error)
	}

	return nil
}