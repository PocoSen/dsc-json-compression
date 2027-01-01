package core

import (
	"fmt"
	"sync"
)

/**
- 这是计数器，统计所有上传的关键字，供字典生成使用
- 其底层是一个Hash Map，单向的，仅仅用作计数
*/

// CountTable 结构体包含一个共享的 CountTable 以及相应的锁
type CountTable struct {
	/**
	Go 中 Map 操作是非线程安全的
	所以使用基于锁的安全访问结构
	*/
	Table      map[string]int64
	TableMutex sync.RWMutex // 哈希表读写锁
}

// NewCountTable 创建计数表
func NewCountTable() *CountTable {
	return &CountTable{
		Table:      make(map[string]int64),
		TableMutex: sync.RWMutex{},
	}
}

// Update Key 计数增加
func (c *CountTable) Update(key string) {
	c.TableMutex.Lock()
	defer c.TableMutex.Unlock()

	c.Table[key]++
}

// BatchUpdateWithCallback  更新一组Keys 计数增加 若为新创建元素 调用absent回调函数
func (c *CountTable) BatchUpdateWithCallback(keys []string, absent func(key string)) {
	c.TableMutex.Lock()
	defer c.TableMutex.Unlock()

	for _, key := range keys {
		if _, exists := c.Table[key]; exists {
			c.Table[key]++
		} else {
			c.Table[key] = 1
			absent(key)
		}
	}
}

// BatchUpdate  更新一组Keys 计数增加
func (c *CountTable) BatchUpdate(keys []string) {
	c.TableMutex.Lock()
	defer c.TableMutex.Unlock()

	for _, key := range keys {
		c.Table[key]++
	}
}

// Get 获取 Key 的值
func (c *CountTable) Get(key string) (int64, bool) {
	c.TableMutex.Lock()
	defer c.TableMutex.Unlock()

	count, exists := c.Table[key]
	return count, exists
}

// GetCountTableCopy  获取 CountTable 副本
func (c *CountTable) GetCountTableCopy() map[string]int64 {
	newTable := make(map[string]int64)

	c.TableMutex.Lock()
	defer c.TableMutex.Unlock()

	for key, value := range c.Table {
		newTable[key] = value
	}

	return newTable
}

// 取字符串
func (c *CountTable) String() string {
	c.TableMutex.Lock()
	defer c.TableMutex.Unlock()

	var result string
	for key, count := range c.Table {
		result += fmt.Sprintf("%s: %d\n", key, count)
	}
	return result
}
