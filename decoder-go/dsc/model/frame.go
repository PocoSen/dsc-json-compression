package model

type Frame struct {
	Version int    // 版本
	Length  int    // 长度
	Payload []byte // 负载
}
