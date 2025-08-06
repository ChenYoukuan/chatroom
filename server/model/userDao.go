package model

import (
	"fmt"
	"encoding/json"
	"chatroom/common/message"
	"github.com/gomodule/redigo/redis"
)

var (
	// UserDao 实例
	MyUserDao *UserDao
)

type UserDao struct {
	//这里可以添加数据库连接等
	pool *redis.Pool

}

//使用工厂模式创建一个 UserDao 实例
func NewUserDao(pool *redis.Pool) *UserDao {
	return &UserDao{
		pool: pool,
	}
}

//根据用户id返回一个 User实例

func (u *UserDao) GetUserById(conn redis.Conn, userId int) (user *User, err error) {
	// conn := u.pool.Get()
	// defer conn.Close()

	res, err := redis.String(conn.Do("HGet", "users", userId))
	if err != nil {
		if err == redis.ErrNil {
			//表示在users哈希中没有找到对应的id
			return nil, ERROR_USER_NOT_EXISTS
		}
		return nil, err
	}

	fmt.Println("从 redis 中取出的 user =", res)

	//将 res 反序列化为 User实例
	user = &User{}
	err = json.Unmarshal([]byte(res), user)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
		return nil, err
	}

	return user, nil
}


//完成一个登录的校验
func (u *UserDao) Login(userId int, userPwd string) (user *User, err error) {
	conn := u.pool.Get()
	defer conn.Close()

	//先根据 userId 去 redis 中查询用户是否存在
	user, err = u.GetUserById(conn, userId)
	if err != nil {
		return nil, err
	}

	//如果用户存在，再判断密码是否正确
	if user.UserPwd != userPwd {
		return nil, ERROR_USER_PWD
	}

	//如果用户存在且密码正确，返回 user 实例
	return user, nil

}


func (u *UserDao) Register(user *message.User) (err error) {
	conn := u.pool.Get()
	defer conn.Close()
	
	_, err = u.GetUserById(conn, user.UserId)
	if err == nil {
		//说明用户已经存在
		return ERROR_USER_EXISTS
	}

	//说明用户不存在，可以完成注册
	data, err := json.Marshal(user)
	if err != nil {
		fmt.Println("json.Marshal err:", err)
		return err
	}

	_, err = conn.Do("HSet", "users", user.UserId, data)
	if err != nil {
		fmt.Println("HSet err:", err)
		return err
	}

	fmt.Println("用户注册成功:", user.UserId)
	return nil
}