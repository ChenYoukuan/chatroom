package message

const (
	LoginMessageType    = "LoginMes"
	LoginResMessageType = "LoginResMes"
	RegisterMessageType = "RegisterMes"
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
	Code  int    `json:"code"`  // 200表示登录成功
	Error string `json:"error"` // 如果登录失败，返回错误信息
}

type RegisterMessage struct {
	//...
}
