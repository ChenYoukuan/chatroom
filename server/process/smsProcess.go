package process

import (
	"chatroom/common/message"
	"chatroom/server/utils"
	"encoding/json"
	"fmt"
	"net"
)

type SmsProcess struct {
}

func (this *SmsProcess) ServerProcessSms(msg *message.Message) (err error) {
	var smsMsg message.SmsMessage
	err = json.Unmarshal([]byte(msg.Data), &smsMsg)
	if err != nil {
		fmt.Println("反序列化失败:", err)
		return
	}
	// 处理短信消息
	fmt.Printf("收到群发消息: %s\n", smsMsg.Content)

	data, err := json.Marshal(msg)
	if err != nil {
		fmt.Println("序列化失败:", err)
		return
	}

	for id, user := range MyUserMgr.onlineUsers {
		if id != smsMsg.User.UserId { // 不通知自己
			this.SendGroupMsg(data, user.Conn)
		}
	}

	return
}


func (this *SmsProcess) SendGroupMsg(data []byte, conn net.Conn) (err error) {
	tf := &utils.Transfer{
		Conn: conn,
	}
	err = tf.WritePkg(data)	
	if err != nil {
		fmt.Println("发送群发消息失败:", err)
		return err
	}
	fmt.Println("群发消息发送成功")
	return nil
}