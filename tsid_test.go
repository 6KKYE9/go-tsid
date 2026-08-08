package main

import (
	"sort"
	"testing"
	"time"
)

var epochMs = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()

func TestNextIncreasing(t *testing.T) {
	g, err := NewGenerator(1)
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() int64 { return epochMs + 1000 } // 固定毫秒，靠序列号区分
	prev := int64(-1)
	for i := 0; i < 50; i++ {
		id := g.Next()
		if id <= prev {
			t.Fatalf("ID 该严格递增: %d <= %d", id, prev)
		}
		prev = id
	}
}

func TestUnique(t *testing.T) {
	g, _ := NewGenerator(7)
	g.now = func() int64 { return epochMs + 2000 }
	ids := make([]int64, 0, 2000)
	for i := 0; i < 2000; i++ {
		ids = append(ids, g.Next())
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("出现重复 ID: %d", id)
		}
		seen[id] = true
	}
}

func TestOrderMatchesTime(t *testing.T) {
	g, _ := NewGenerator(3)
	g.now = func() int64 { return epochMs + 5000 }
	ids := []int64{g.Next(), g.Next()}
	// 进入更晚的毫秒
	g.now = func() int64 { return epochMs + 6000 }
	ids = append(ids, g.Next())
	if !sort.SliceIsSorted(ids, func(i, j int) bool { return ids[i] < ids[j] }) {
		t.Error("时间戳大的 ID 该更大")
	}
	_, node := Parse(ids[0])
	if node != 3 {
		t.Errorf("Parse 节点该是 3，得到 %d", node)
	}
}

func TestBadNode(t *testing.T) {
	if _, err := NewGenerator(2048); err == nil {
		t.Error("节点号超范围该报错")
	}
}
