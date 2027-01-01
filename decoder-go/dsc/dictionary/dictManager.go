package dictionary

import (
	"DSC_Middleware_Core/dsc/dictionary/core"
	"DSC_Middleware_Core/dsc/dictionary/pusher"
	"DSC_Middleware_Core/dsc/model"
	"log"
)

var dictGroup = core.NewDictTableGroup() // 创建字典表

// GetCheckSum 获取字典校验码
func GetCheckSum(version int) (string, error) {
	return dictGroup.GetCheckSum(version)
}

// GetDictionary 获取压缩字典
// intKey 已编码的键名; stringKey 未编码的键名
func GetDictionary(version int, intKey []int64, stringKey []string) (map[string]int, error) {
	// 获取编码字典
	intStrMap, err := dictGroup.GetKeyByCode(version, intKey)
	if err != nil {
		return nil, err
	}

	// 构造返回值
	StrIntMap := make(map[string]int)
	for intKey, strKey := range intStrMap {
		StrIntMap[strKey] = int(intKey)
	}

	// 计数器更新计次, 提交两方面的关键字
	decodeDictKeys := core.GetMapAllStringValues(intStrMap)
	dictGroup.CountTable.BatchUpdate(append(stringKey, decodeDictKeys...))

	// 压缩字典更新
	dictGroup.Push(stringKey)

	return StrIntMap, nil
}

func DistributeDictionary(msg *model.DSCMessage) {
	distributeDict, err := dictGroup.GenerateDistributeDict(msg.UnCodeKeys)
	if err != nil {
		log.Panic(err)
	}

	pusher.DistributeDict(*msg, distributeDict)
}

func GenerateNewDict(w float64) error {
	return dictGroup.GenerateNewDict(w)
}

// GetDictTableGroup 获取 GetDictTableGroup 副本
func GetDictTableGroup() (map[string]interface{}, error) {
	// 返回 CurrentVersion	CurrentCheckSum	CurrentTable
	// 返回 JSON格式

	// type Table struct {
	// 	Table      *Bimap       // 数据词典存储单元 - 使用双向哈希表存储
	// 	TableMutex sync.RWMutex // Table 读写锁
	// 	NextID     int64        // 下一个ID号
	// 	IDMutex    sync.RWMutex // 读写锁
	// 	checkSum   string       // 校验码
	// }

	// // TableGroup DictTableGroup 字典组结构
	// type TableGroup struct {
	// 	CurrentVersion  int
	// 	CurrentCheckSum string
	// 	TableGroup      []*Table     // 不存储实体, 仅仅存储指针
	// 	LockMutex       sync.RWMutex // 更新Version的时候需要用锁, 更新TableGroup的使用锁,
	// 	CountTable      *CountTable  // 计次表 - 全局计次表
	// }

	res := make(map[string]interface{})
	res["CurrentVersion"], res["checksum"], res["table"] = dictGroup.GetCurrentDictTableCopy()

	// json, err := json.Marshal(res)
	// if err != nil {
	// 	return "", err
	// }

	return res, nil
}

// GetCountTable 获取 GetCountTable 副本
func GetCountTable() (map[string]int64, error) {
	// 返回 CountTable JSON格式
	ct := dictGroup.CountTable.GetCountTableCopy()

	// json, err := json.Marshal(ct)
	// if err != nil {
	// 	return "", err
	// }

	return ct, nil
}

func RePublish(msg *model.DSCMessage, phrasedPayload interface{}) {
	pusher.RePublish(*msg, phrasedPayload)
}
