package main

import (
	"chatroom/client/process"
	"fmt"
)

var userId int
var userPwd string
var userName string

func main() {
	//接收用户的选择
	//判断是否还继续显示菜单
	var key int
	// var loop = true

	for true {
		fmt.Println("============欢迎登录多人聊天系统============")
		fmt.Println("  1 登录聊天室")
		fmt.Println("  2 注册用户")
		fmt.Println("  3 退出系统")
		fmt.Println("请选择 1~3：")
		fmt.Scanf("%d\n", &key)
		switch key {
		case 1:
			fmt.Println("登录聊天室")
			fmt.Println("请输入用户的id号:")
			fmt.Scanf("%d\n", &userId)
			fmt.Println("请输入用户的密码:")
			fmt.Scanf("%s\n", &userPwd)
			// 完成登录
			//1. 创建一个 UserProcess的示例
			up := &process.UserProcess{}
			//2. 调用 Login 方法完成登录
			err := up.Login(userId, userPwd)
			if err != nil {
				fmt.Println("登录失败:", err)
			} else {
				// 登录成功，显示菜单
				process.ShowMenu()
			}
		case 2:
			// 进行用户注册
			fmt.Println("注册用户")
			fmt.Println("请输入用户的id号:")
			fmt.Scanf("%d\n", &userId)
			fmt.Println("请输入用户的密码:")
			fmt.Scanf("%s\n", &userPwd)
			fmt.Println("请输入用户的姓名:")
			fmt.Scanf("%s\n", &userName)
			up := &process.UserProcess{}
			err := up.Register(userId, userPwd, userName)
			if err != nil {
				fmt.Println("注册失败:", err)
			} else {
				fmt.Println("注册成功，请登录")
			}
		case 3:
			fmt.Println("退出聊天室")
		default:
			fmt.Println("请重新输入")
		}
	}

	// if key == 1 {
	// 	//说明用户需要登录
	// 	fmt.Println("请输入用户的id号:")
	// 	fmt.Scanf("%d\n", &userId)
	// 	fmt.Println("请输入用户的密码:")
	// 	fmt.Scanf("%s\n", &userPwd)
	// 	//先把登录的函数写到另外一个文件
	// 	err := login(userId, userPwd)
	// 	if err != nil {
	// 		fmt.Println(err)
	// 	}
	// } else if key == 2 {
	// 	fmt.Println("进行用户注册")
	// }
}
