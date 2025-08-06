package process

import (
	"chatroom/common/message"
	"encoding/json"
	"fmt"
)
func outputGroupMsg(msg *message.Message) {
	// 输出群发消息
	var smsMsg message.SmsMessage
	err := json.Unmarshal([]byte(msg.Data), &smsMsg)
	if err != nil {
		fmt.Println("json.Unmarshal err = ", err)
		return
	}
	fmt.Printf("收到群发消息 [%s]: %s\n", smsMsg.User.UserName, smsMsg.Content)
}