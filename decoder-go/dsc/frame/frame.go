package frame

import (
	"DSC_Middleware_Core/dsc/dictionary"
	"DSC_Middleware_Core/dsc/model"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
)

// Parse 传输帧解析
func Parse(msg *model.DSCMessage) error {
	parse, err := parse(msg.MqttReport.Payload)
	if err != nil {
		return errors.New("frame parse error: " + err.Error())
	}
	fmt.Println("version:", parse.Version, "length:", parse.Length, "Payload:", parse.Payload)

	// 获取字典校验码
	checkKey, err := dictionary.GetCheckSum(parse.Version)
	if err != nil {
		return errors.New("version get error: " + err.Error())
	}
	fmt.Println("checkKey:", checkKey)

	// 传输帧解密
	plainText := decryption(checkKey, parse.Payload)
	log.Printf("Decryption: %02X\n", plainText)

	msg.Frame = parse
	msg.PlainText = plainText

	return nil
}

// parse 传输帧解析
func parse(raw []byte) (model.Frame, error) {
	var err error = nil
	var frame = model.Frame{
		Version: -1,
		Length:  -1,
		Payload: nil,
	}

	frame.Version, frame.Length, frame.Payload, err = parseCore(raw)

	return frame, err
}

// Decryption 使用 key 对 payload 进行解密
func decryption(key string, ciphertext []byte) []byte {
	// 对 key 进行 SHA-256
	h := sha256.New()
	h.Write([]byte(key))

	// 将 key 与 密文 进行循环异或操作
	plaintext := xor(ciphertext, h.Sum(nil))

	return plaintext
}

// 传输帧解析核
func parseCore(data []byte) (int, int, []byte, error) {
	// 传输帧长度过低
	if len(data) < 1 {
		return 0, 0, nil, errors.New("data too short")
	}

	// 协议帧头解码
	version, length := headDecode(data[0])

	// 变长长度解码 解析出payload长度以及起始位置
	payloadLength := 0 // 假定消息负载长度
	payloadIndex := 1  // 假设消息负载起始位置
	if length < 24 {   // 5bit 内
		payloadLength = length
	} else if length == 24 { // 1Byte 内 8位整型
		if len(data) < 2 {
			return 0, 0, nil, errors.New("data too short for 1-byte length")
		}
		payloadLength = int(data[1])
		payloadIndex = 2
	} else if length == 25 { // 2Byte 内 16位整型
		if len(data) < 3 {
			return 0, 0, nil, errors.New("data too short for 2-byte length")
		}
		payloadLength = int(binary.BigEndian.Uint16(data[1:3]))
		payloadIndex = 3
	} else if length == 26 { // 4Byte 内 32位整型
		if len(data) < 5 {
			return 0, 0, nil, errors.New("data too short for 4-byte length")
		}
		payloadLength = int(binary.BigEndian.Uint32(data[1:5]))
		payloadIndex = 5
	} else { // 再大就不解析了
		return 0, 0, nil, errors.New("decode failed: encoding not supported")
	}

	if len(data) < payloadIndex+payloadLength {
		return 0, 0, nil, errors.New("data too short for specified length")
	}
	ciphertext := data[payloadIndex : payloadIndex+payloadLength] // payload切片

	// 返回版本、payload长度和加密的数据
	return version, payloadLength, ciphertext, nil
}

// 传输帧 帧头 解码
func headDecode(byteHead byte) (int, int) {
	version := (byteHead >> 5) & 0x07 // 解码版本号
	length := int(byteHead & 0x1F)    // 解码长度
	return int(version), length
}

// 循环异或运算
func xor(ciphertext, key []byte) []byte {
	result := make([]byte, len(ciphertext))

	keyLen := len(key)
	for i := 0; i < len(ciphertext); i++ {
		j := i % keyLen
		result[i] = ciphertext[i] ^ key[j]
	}

	return result
}
