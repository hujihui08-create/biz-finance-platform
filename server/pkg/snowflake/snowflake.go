package snowflake

import (
	"encoding/base64"
	"fmt"
	"sync"
	"time"
)

const (
	epoch        = 1700000000000 // 自定义起始时间戳（毫秒）
	workerBits   = 5             // 机器节点 ID 位数
	datacenterBits = 5           // 数据中心 ID 位数
	sequenceBits = 12            // 序列号位数

	maxWorkerID     = -1 ^ (-1 << workerBits)
	maxDatacenterID = -1 ^ (-1 << datacenterBits)
	maxSequence     = -1 ^ (-1 << sequenceBits)

	workerShift      = sequenceBits
	datacenterShift  = sequenceBits + workerBits
	timestampShift   = sequenceBits + workerBits + datacenterBits
)

// Generator 雪花算法 ID 生成器
type Generator struct {
	mu           sync.Mutex
	lastTimestamp int64
	workerID     int64
	datacenterID int64
	sequence     int64
}

var (
	defaultGenerator *Generator
	once             sync.Once
)

// New 创建雪花算法 ID 生成器
func New(workerID, datacenterID int64) (*Generator, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, fmt.Errorf("worker ID must be between 0 and %d", maxWorkerID)
	}
	if datacenterID < 0 || datacenterID > maxDatacenterID {
		return nil, fmt.Errorf("datacenter ID must be between 0 and %d", maxDatacenterID)
	}
	return &Generator{
		workerID:     workerID,
		datacenterID: datacenterID,
	}, nil
}

// NextID 生成下一个唯一 ID
func (g *Generator) NextID() (uint64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	timestamp := time.Now().UnixMilli()

	if timestamp < g.lastTimestamp {
		return 0, fmt.Errorf("clock moved backwards, refusing to generate ID")
	}

	if timestamp == g.lastTimestamp {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			for timestamp <= g.lastTimestamp {
				timestamp = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTimestamp = timestamp

	id := ((timestamp - epoch) << timestampShift) |
		(g.datacenterID << datacenterShift) |
		(g.workerID << workerShift) |
		g.sequence

	return uint64(id), nil
}

// NextString 生成下一个唯一 ID 的字符串形式
func (g *Generator) NextString() (string, error) {
	id, err := g.NextID()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", id), nil
}

// NextBase64 生成下一个唯一 ID 的 Base64 短码
func (g *Generator) NextBase64() (string, error) {
	id, err := g.NextID()
	if err != nil {
		return "", err
	}
	b := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		b[i] = byte(id)
		id >>= 8
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// InitDefault 初始化默认全局生成器（workerID=1, datacenterID=1）
func InitDefault() {
	once.Do(func() {
		var err error
		defaultGenerator, err = New(1, 1)
		if err != nil {
			panic(fmt.Sprintf("failed to init snowflake generator: %v", err))
		}
	})
}

// GetDefault 获取默认全局生成器
func GetDefault() *Generator {
	InitDefault()
	return defaultGenerator
}

// NextID 使用默认生成器生成 ID
func NextID() (uint64, error) {
	return GetDefault().NextID()
}

// NextString 使用默认生成器生成字符串形式 ID
func NextString() (string, error) {
	return GetDefault().NextString()
}
