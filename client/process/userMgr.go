package process

import (
	"fmt"
	"chatroom/common/message"
	"chatroom/client/model"	
)

var onlineUsers = make(map[int]*message.User)

var curUser model.CurUser

func outputOnlineUsers() {

	//显示在线用户列表
	for id, _ := range onlineUsers {
		fmt.Println("用户ID: ", id)
	}
}


//编写一个方法处理用户状态通知消息
func updateUserStatus(notifyMsg *message.NotifyUserStatusMessage) {

	user, ok := onlineUsers[notifyMsg.UserId]
	if !ok {
		// 如果用户不存在，创建一个新的用户
		user = &message.User{
			UserId: notifyMsg.UserId,
		}
	}

	// 更新用户状态
	user.UserStatus = notifyMsg.UserStatus

	onlineUsers[notifyMsg.UserId] = user

	outputOnlineUsers()
}