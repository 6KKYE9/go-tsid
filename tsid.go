package main

import (
	"errors"
	"sync/atomic"
	"time"
)

// Generator 生成时间有序、可排序的唯一 ID。
// 结构：41 位毫秒时间戳 + 12 位序列号 + 10 位节点号（简化版雪花）。
type Generator struct {
	node   int64
	seq    int64
	lastMs int64
	epoch  int64
	now    func() int64
}

const (
	tsBits   = 41
	seqBits  = 12
	nodeBits = 10
	seqMask  = (1 << seqBits) - 1
)

var ErrNode = errors.New("tsid: 节点号要在 0~1023 之间")

func NewGenerator(node int64) (*Generator, error) {
	if node < 0 || node >= (1<<nodeBits) {
		return nil, ErrNode
	}
	return &Generator{
		node:  node,
		epoch: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli(),
		now:   func() int64 { return time.Now().UnixMilli() },
	}, nil
}

// Next 返回下一个 ID，同一毫秒内靠序列号区分，保证严格递增。
func (g *Generator) Next() int64 {
	ms := g.now() - g.epoch
	for {
		prev := atomic.LoadInt64(&g.lastMs)
		if ms == prev {
			// 同一毫秒，序列号 +1
			seq := atomic.AddInt64(&g.seq, 1) & seqMask
			if seq == 0 {
				// 这毫秒用光了，等下一毫秒
				ms = g.now() - g.epoch
				continue
			}
			return (ms << (seqBits + nodeBits)) | (seq << nodeBits) | g.node
		}
		// 进入新毫秒，序列号归零
		if atomic.CompareAndSwapInt64(&g.lastMs, prev, ms) {
			atomic.StoreInt64(&g.seq, 0)
			return (ms << (seqBits + nodeBits)) | g.node
		}
	}
}

// Parse 从 ID 里拆出毫秒时间戳（相对 epoch）
func Parse(id int64) (ms int64, node int64) {
	ms = id >> (seqBits + nodeBits)
	node = id & ((1 << nodeBits) - 1)
	return
}
