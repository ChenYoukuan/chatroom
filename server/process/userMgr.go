package process

import (

)

var (
	MyUserMgr *UserMgr
)

type UserMgr struct {
	onlineUsers map[int]*UserProcess //在线用户的map
}

//完成对userMgr初始化工作
func init() {
	MyUserMgr = &UserMgr{
		onlineUsers: make(map[int]*UserProcess),
	}
}

//添加在线用户
func (this *UserMgr) AddOnlineUser(up *UserProcess){
	this.onlineUsers[up.UserId] = up
}

//删除在线用户
func (this *UserMgr) DelOnlineUser(userId int){
	delete(this.onlineUsers, userId)
}

//获取在线用户列表
func (this *UserMgr) GetAllOnlineUsers() map[int]*UserProcess {
	return this.onlineUsers
}

//根据用户ID获取在线用户
func (this *UserMgr) GetOnlineUserById(userId int) (*UserProcess, bool) {
	up, ok := this.onlineUsers[userId]
	return up, ok
}