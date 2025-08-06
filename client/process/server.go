package process

import (
	"fmt"
	"chatroom/client/utils"
	"net"
)

//显示登录成功后的界面
func ShowMenu() {
	//这里可以显示登录成功后的菜单
	fmt.Println("============欢迎登录聊天室============")
	fmt.Println("1. 显示在线用户列表")
	fmt.Println("2. 发送消息")
	fmt.Println("3. 信息列表")
	fmt.Println("4. 退出聊天室")
	fmt.Print("请选择(1-4): ")
	//这里可以添加更多的功能
	var choice int
	fmt.Scanf("%d\n", &choice)
	switch choice {
	case 1:
		fmt.Println("显示在线用户列表")
	case 2:
		fmt.Println("发送消息")
	case 3:
		fmt.Println("信息列表")
	case 4:
		fmt.Println("退出聊天室")
	default:
		fmt.Println("无效选择")
		ShowMenu() // 重新显示菜单	
	}
}



//和服务器端保持通讯
func ProcessServerMsg(conn net.Conn){
	//创建 transfer 示例
	tf := &utils.Transfer{
		Conn : conn,
	}
	for {
		fmt.Println("客户端正在等待服务器发送的消息...")
		msg, err := tf.ReadPkg()
		if err != nil {
			fmt.Println("tf.Read err = ", err)
			return 
		}
		//处理读到的消息
		fmt.Println(msg)
	}

}
