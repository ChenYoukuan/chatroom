package message

const (
	LoginMessageType    = "LoginMes"
	LoginResMessageType = "LoginResMes"
	RegisterMessageType = "RegisterMes"
	RegisterResMessageType = "RegisterResMes"
	NotifyUserStatusMessageType = "NotifyUserStatusMes"
	SmsMessageType      = "SmsMes"
)

//定义几个用户状态的常量
const (
	UserOnline = iota // 在线
	UserOffline       // 离线
	UserBusyStatus    // 忙碌
)

type Message struct {
	Type string `json:"type"` // 消息类型
	Data string `json:"data"` // 消息内容
}

type LoginMessage struct {
	UserId   int    `json:"userId"`
	UserPwd  string `json:"userPwd"`
	UserName string `json:"userName"`
}

type LoginResMessage struct {
	Code    int    `json:"code"`    // 200表示登录成功
	UsersId []int  `json:"userId"`  // 登录成功后返回用户ID
	Error   string `json:"error"`   // 如果登录失败，返回错误信息
}

type RegisterMessage struct {
	User User `json:"user"`
}

type RegisterResMessage struct {
	Code  int    `json:"code"`  // 200表示注册成功
	Error string `json:"error"` // 如果注册失败，返回错误信息
}

//通知用户状态消息的结构体
type NotifyUserStatusMessage struct {
	UserId     int    `json:"userId"`     // 用户ID
	UserStatus int    `json:"userStatus"` // 用户状态
}

//新增加一个SmsMessage结构体
type SmsMessage struct {
	User    `json:"user"` // 发送消息的用户
	Content string `json:"content"` // 消息内容
}