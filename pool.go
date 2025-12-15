package log

import "sync"

// PoolStats 对象池统计信息
type PoolStats struct {
	Hits   int64 // 池命中次数
	Misses int64 // 池未命中次数
}

var poolStats struct {
	sync.RWMutex
	hits   int64
	misses int64
}

// GetPoolStats 获取对象池统计信息
func GetPoolStats() PoolStats {
	poolStats.RLock()
	defer poolStats.RUnlock()
	return PoolStats{
		Hits:   poolStats.hits,
		Misses: poolStats.misses,
	}
}

// ResetPoolStats 重置对象池统计信息
func ResetPoolStats() {
	poolStats.Lock()
	defer poolStats.Unlock()
	poolStats.hits = 0
	poolStats.misses = 0
}
