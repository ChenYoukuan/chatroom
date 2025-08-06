package utils

import (
	"chatroom/common/message"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
)

type Transfer struct {
	Conn   net.Conn   //连接
	Buffer [4096]byte //用于读写数据的缓冲
}

func (this *Transfer) ReadPkg() (msg message.Message, err error) {
	// buffer := make([]byte, 4096)

	_, err = this.Conn.Read(this.Buffer[:4])
	if err != nil {
		err = errors.New("读取数据包长度失败\n")
		return
	}
	var pkgLen uint32
	pkgLen = binary.BigEndian.Uint32(this.Buffer[:4])
	// fmt.Println("数据包长度:", pkgLen)

	// 读取数据包内容
	_, err = this.Conn.Read(this.Buffer[:pkgLen])
	if err != nil {
		err = errors.New("读取数据包内容失败\n")
		return msg, err
	}
	fmt.Println("数据包内容:", string(this.Buffer[:pkgLen]))

	err = json.Unmarshal(this.Buffer[:pkgLen], &msg)
	if err != nil {
		err = errors.New("反序列化失败\n")
		return msg, err
	}
	fmt.Println("ReadPkg()解析的消息:", msg)
	return msg, nil
}

func (this *Transfer) WritePkg(data []byte) (err error) {
	var pkgLen uint32 = uint32(len(data))
	//将数据包长度转换为字节切片
	// pkgLenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(this.Buffer[:4], pkgLen)

	//将数据包长度发送给服务器
	_, err = this.Conn.Write(this.Buffer[:4])
	if err != nil {
		fmt.Println("发送数据包长度失败:", err)
		return err
	}
	//将数据包内容发送给服务器
	_, err = this.Conn.Write(data)
	if err != nil {
		fmt.Println("发送数据包内容失败:", err)
		return err
	}
	return nil
}
