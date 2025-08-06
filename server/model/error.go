package model

import (
	"errors"
)

//根据需要自定义一些错误类型

var (
	ERROR_USER_NOT_EXISTS = errors.New("用户未找到")
	ERROR_USER_EXISTS     = errors.New("用户已存在")
	ERROR_USER_PWD        = errors.New("用户密码错误")
)