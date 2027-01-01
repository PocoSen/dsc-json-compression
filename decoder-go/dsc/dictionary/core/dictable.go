package core

import (
	"errors"
	"github.com/goccy/go-json"
	"log"
	"strconv"
	"sync"
	"time"
)

/**
- 这是DSC中的核心库之一，进行字典管理
*/

// Table DictTable 字典结构
type Table struct {
	Table      *Bimap       // 数据词典存储单元 - 使用双向哈希表存储
	TableMutex sync.RWMutex // Table 读写锁
	NextID     int64        // 下一个ID号
	IDMutex    sync.RWMutex // 读写锁
	checkSum   string       // 校验码
}

// TableGroup DictTableGroup 字典组结构
type TableGroup struct {
	CurrentVersion  int
	CurrentCheckSum string
	TableGroup      []*Table     // 不存储实体, 仅仅存储指针
	LockMutex       sync.RWMutex // 更新Version的时候需要用锁, 更新TableGroup的使用锁,
	CountTable      *CountTable  // 计次表 - 全局计次表
}

// NewDictTableGroup 创建字典组
func NewDictTableGroup() *TableGroup {
	dtg := &TableGroup{
		CurrentVersion: 0,
		TableGroup:     make([]*Table, 8),
		LockMutex:      sync.RWMutex{},
		CountTable:     NewCountTable(),
	}

	// 预创建所有
	for i := 0; i < 8; i++ {
		dtg.TableGroup[i] = &Table{
			Table:      NewBimap(),
			TableMutex: sync.RWMutex{},
			NextID:     -1, // -1 表示当前表 未启用
			IDMutex:    sync.RWMutex{},
			checkSum:   "", // 对于版本为0的字典, 是无校验的, 同时也是非循环使用的
		}
	}

	dtg.TableGroup[0].NextID = 0 // 启用0号表
	dtg.CurrentCheckSum = dtg.TableGroup[0].checkSum

	return dtg
}

// 判断是否为合法的版本号
func isErrorVersion(version int) bool {
	return version >= 8 || version < 0
}

// GetCurrentVersionSafe 获取当前字典版本号
func (dtg *TableGroup) GetCurrentVersionSafe() (int, string) {
	dtg.LockMutex.RLock()
	defer dtg.LockMutex.RUnlock()

	return dtg.CurrentVersion, dtg.CurrentCheckSum
}

// GetCurrentDictTableCopy  获取当前字典的副本 返回 字典的版本、校验码、内容，
func (dtg *TableGroup) GetCurrentDictTableCopy() (int, string, map[string]int64) {
	dtg.LockMutex.RLock()
	defer dtg.LockMutex.RUnlock()

	version := dtg.CurrentVersion
	checkSum := dtg.CurrentCheckSum

	dtg.TableGroup[version].TableMutex.RLock()
	table := dtg.TableGroup[version].Table.GetKeyTableCopy()
	dtg.TableGroup[version].TableMutex.RUnlock()

	return version, checkSum, table
}

// Push 增加新元素
func (dtg *TableGroup) Push(keys []string) {
	/**
	函数: 压入新元素
	说明: 新元素只能压入到最新版本的字典中, 压入关键字数组
	*/
	dtg.LockMutex.RLock()         // 读取dtg - 读锁
	defer dtg.LockMutex.RUnlock() // 释放读锁

	dtg.TableGroup[dtg.CurrentVersion].TableMutex.Lock()         // 更新Table - 写锁
	defer dtg.TableGroup[dtg.CurrentVersion].TableMutex.Unlock() // 释放写锁

	dtg.TableGroup[dtg.CurrentVersion].IDMutex.Lock() // 锁住NextID
	for _, key := range keys {
		// 在最新版本的表中压入 元素 以及 表的下一个ID
		err := dtg.TableGroup[dtg.CurrentVersion].Table.Put(key, dtg.TableGroup[dtg.CurrentVersion].NextID)
		if err != nil {
			log.Println(key, ": ", err.Error()) // 压入失败
		} else { // 压入成功 -- NextID + 1
			dtg.TableGroup[dtg.CurrentVersion].NextID++
		}
	}
	dtg.TableGroup[dtg.CurrentVersion].IDMutex.Unlock() // 解锁NextID
}

// GetKeyByCode 查询 - 以Version、Code查Key - 返回map[int64]string - 解析用
func (dtg *TableGroup) GetKeyByCode(version int, codes []int64) (map[int64]string, error) {
	/*
		以Code读取Keys
		返回:
			map[int64]string
	*/
	if isErrorVersion(version) { // 合法值校验
		return nil, errors.New("version range error: " + string(rune(version)))
	}

	dtg.LockMutex.RLock()         // 读DTG锁
	defer dtg.LockMutex.RUnlock() // 释放DTG锁

	// 判断是否为合法的version
	if dtg.TableGroup[version].NextID == -1 { // NextID为-1代表该version并没有启用
		return nil, errors.New("version is unused: " + string(rune(version)))
	}

	dtg.TableGroup[version].TableMutex.RLock()         // 读DT锁
	defer dtg.TableGroup[version].TableMutex.RUnlock() // 释放DT锁

	result := make(map[int64]string)
	for _, code := range codes {
		key, res := dtg.TableGroup[version].Table.GetByValue(code)
		if res {
			result[code] = key
		} // 如果存在存储, 这里仅仅解析存在的, 若来的数量 不等于 出的数量 则不完整
	}

	return result, nil
}

// GetCodeByKey 查询 - 以Version、Code查Key - 返回map[int64]string - 生成字典用
func (dtg *TableGroup) GetCodeByKey(version int, keys []string) (map[string]int64, error) {
	/*
		以Keys读取Codes
		返回:
			map[string]int
	*/
	if isErrorVersion(version) { // 合法值校验
		return nil, errors.New("version range error: " + string(rune(version)))
	}

	dtg.LockMutex.RLock()         // 读DTG锁
	defer dtg.LockMutex.RUnlock() // 释放DTG锁

	// 判断是否为合法的version
	if dtg.TableGroup[version].NextID == -1 { // NextID为-1代表该version并没有启用
		return nil, errors.New("version is unused: " + string(rune(version)))
	}

	dtg.TableGroup[version].TableMutex.RLock()         // 读DT锁
	defer dtg.TableGroup[version].TableMutex.RUnlock() // 释放DT锁

	result := make(map[string]int64)
	for _, key := range keys {
		code, res := dtg.TableGroup[version].Table.GetByKey(key)
		if res {
			result[key] = code
		} // 如果存在存储, 这里仅仅解析存在的, 若来的数量 不等于 出的数量 则不完整
	}

	return result, nil
}

// GetCheckSum 获取CheckSum
func (dtg *TableGroup) GetCheckSum(version int) (string, error) {
	if version >= 8 || version < 0 { // 合法值校验
		return "", errors.New("version range error: " + string(rune(version)))
	}

	dtg.LockMutex.RLock()         // 读DTG锁
	defer dtg.LockMutex.RUnlock() // 释放DTG锁

	// 判断是否为合法的version
	if dtg.TableGroup[version].NextID == -1 { // NextID为-1代表该version并没有启用
		return "", errors.New("version is unused: " + string(rune(version)))
	}

	return dtg.TableGroup[version].checkSum, nil
}

// GenerateDistributeDict 生成 设备分发字典
func (dtg *TableGroup) GenerateDistributeDict(keys []string) (string, error) {
	/**
	生成 设备分发字典
	关于字典下发要下发3种内容: 版本号, 校验码, 字典
	字典下发的机制: 全量下发, 增量下发
		暂时使用全量下发
	    版本为最新的版本
		全量下发还是增量下发的逻辑，由客户端处理而非服务端，服务端进行统一下发。
	*/
	type DistributeDict struct {
		Version  int              `json:"version"`
		CheckSum string           `json:"checksum"`
		Dict     map[string]int64 `json:"dict"`
	}

	var distributeDict DistributeDict

	version, checksum := dtg.GetCurrentVersionSafe() // 获取现行版本号
	dictMap, err := dtg.GetCodeByKey(version, keys)
	if err != nil {
		return "", err
	}

	if len(dictMap) == 0 {
		return "", nil // 这里未查询到DictMap 返回空
	}

	// 构造下发包
	distributeDict.Version, distributeDict.CheckSum = version, checksum
	distributeDict.Dict = dictMap

	// 将 distributeDict 转化成 字符串
	distributeDictString, err := json.Marshal(distributeDict)
	if err != nil {
		return "", err
	}

	return string(distributeDictString), nil
}

// generateVersionDict 生成 设备分发字典
func (dtg *TableGroup) generateVersionDict() string {
	/**
	- 仅仅下发版本号与校验码
	*/
	type DistributeDict struct {
		Version  int              `json:"version"`
		CheckSum string           `json:"checksum"`
		Dict     map[string]int64 `json:"dict"`
	}

	var distributeDict DistributeDict

	version, checksum := dtg.GetCurrentVersionSafe() // 获取现行版本号

	// 构造下发包
	distributeDict.Version, distributeDict.CheckSum = version, checksum
	distributeDict.Dict = map[string]int64{} // 空的

	// 将 distributeDict 转化成 字符串
	distributeDictString, err := json.Marshal(distributeDict)
	if err != nil {
		return ""
	}

	return string(distributeDictString)
}

// GenerateNewDict 迁入到新词典
func (dtg *TableGroup) GenerateNewDict(w float64) error {
	// 锁住DTG - 更新DTG了
	dtg.LockMutex.Lock()
	defer dtg.LockMutex.Unlock() // 释放锁

	// 读取计数器
	ct := dtg.CountTable.GetCountTableCopy() // 直接获取一个副本

	// 生成新字典
	dictMap, err := ExportNewDictionary(ct, w)
	if err != nil {
		return err
	}

	// 生成新字典信息 - 通过dictMap生成新的Bimap
	bimap := NewBimap()
	for k, v := range dictMap {
		err := bimap.Put(k, int64(v))
		if err != nil {
			log.Println(err)
		}
	}

	// 获取下一个版本号
	nextVersion := (dtg.CurrentVersion + 1) % len(dtg.TableGroup) // 环形获取下一个可用的版本号
	if nextVersion == 0 {                                         // 0 为保留版本 默认密钥 执行非替换
		nextVersion = 1
	}

	// 更新指定版本号的用户字典
	nextTable := dtg.TableGroup[nextVersion] // 获取下一版表指针 ?要不要判断是否空指针 前边已经申请了空间 保险一点吧
	if nextTable == nil {
		return errors.New("failed to gene dict: nextTable is nil")
	}

	// 更新相关参数 - 不申请内存
	nextTable.Table = bimap                                       // 更新字典表 指针更新
	nextTable.NextID = int64(len(dictMap))                        // 更新下一个位置的索引 也就是dictMap的长度
	nextTable.checkSum = strconv.FormatInt(time.Now().Unix(), 16) // 更新校验码 - 用时间戳吧

	// 更新DTG
	dtg.CurrentVersion = nextVersion
	dtg.CurrentCheckSum = nextTable.checkSum

	return nil
}
