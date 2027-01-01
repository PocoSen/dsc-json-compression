package core

/**
- 双向哈希表
- 注意: 非线程安全操作
- 双向哈希表是Dict的存储底层，通过双向索引能够快速进行正查询与逆查询
*/

import (
	"errors"
	"strconv"
)

type Bimap struct {
	keyToValue map[string]int64
	valueToKey map[int64]string
}

// NewBimap 创建新的BiMap
func NewBimap() *Bimap {
	return &Bimap{
		keyToValue: make(map[string]int64),
		valueToKey: make(map[int64]string),
	}
}

// Put 推入新元素 要求key, value必须唯一
func (b *Bimap) Put(key string, value int64) error {
	if b.HasKey(key) {
		return errors.New("key already exists: " + key)
	}
	if b.HasValue(value) {
		return errors.New("value already exists: " + strconv.FormatInt(value, 10))
	}

	b.keyToValue[key] = value
	b.valueToKey[value] = key
	return nil
}

// GetByKey key -> value
func (b *Bimap) GetByKey(key string) (int64, bool) {
	value, exists := b.keyToValue[key]
	return value, exists
}

// GetByValue value -> key
func (b *Bimap) GetByValue(value int64) (string, bool) {
	key, exists := b.valueToKey[value]
	return key, exists
}

// HasKey key 是否已经存在
func (b *Bimap) HasKey(key string) bool {
	_, exists := b.keyToValue[key]
	return exists
}

// HasValue Value 是否已存在
func (b *Bimap) HasValue(value int64) bool {
	_, exists := b.valueToKey[value]
	return exists
}

// RemoveByKey 通过 key 移除 元素
func (b *Bimap) RemoveByKey(key string) bool {
	value, exists := b.keyToValue[key]
	if !exists {
		return false
	}

	delete(b.keyToValue, key)
	delete(b.valueToKey, value)
	return true
}

// RemoveByValue 通过 value 移除 元素
func (b *Bimap) RemoveByValue(value int64) bool {
	key, exists := b.valueToKey[value]
	if !exists {
		return false
	}

	delete(b.valueToKey, value)
	delete(b.keyToValue, key)
	return true
}

// GetKeyTableCopy 获取String-Int
func (b *Bimap) GetKeyTableCopy() map[string]int64 {
	res := make(map[string]int64)

	for k, v := range b.keyToValue {
		res[k] = v
	}

	return res
}

// GetValueTableCopy 获取Int-String
func (b *Bimap) GetValueTableCopy() map[int64]string {
	res := make(map[int64]string)

	for v, k := range b.valueToKey {
		res[v] = k
	}

	return res
}
