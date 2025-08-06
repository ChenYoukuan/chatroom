package process

import (
	"chatroom/common/message"
	_ "chatroom/client/model"
	"chatroom/client/utils"
	"encoding/json"
	"fmt"
)

type SmsProcess struct {
	
}

func (sp *SmsProcess) SendGroupMsg(content string) (err error) {
	var msg message.Message
	msg.Type = message.SmsMessageType

	
	var smsMsg message.SmsMessage
	smsMsg.UserId = curUser.UserId // 获取当前用户ID
	smsMsg.UserName = curUser.UserName // 获取当前用户名
	smsMsg.Content = content

	data, err := json.Marshal(smsMsg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return
	}

	msg.Data = string(data)
	data, err = json.Marshal(msg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return err
	}	
	tf := &utils.Transfer{
		Conn: curUser.Conn, // 使用当前用户的连接
	}
	err = tf.WritePkg(data)
	if err != nil {
		fmt.Println("发送数据包失败:", err)
		return err
	}
	fmt.Println("消息发送成功")
	return nil
}