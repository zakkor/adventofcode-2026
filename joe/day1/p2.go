package day1

import (
	"container/heap"

	"github.com/zakkor/adventofcode-2026/container"
)

type idFreqMax struct {
	id   int
	freq int
}

func (i idFreqMax) Less(o any) bool {
	return i.freq >= o.(idFreqMax).freq
}

func p2(ids []int) int {
	freqs := make(map[int]int)
	for _, id := range ids {
		freqs[id]++
	}

	h := container.NewArrayHeap[idFreqMax]()
	for id, freq := range freqs {
		idf := idFreqMax{id, freq}

		if h.Len() < 3 {
			heap.Push(h, idf)
			continue
		}

		if idf.freq < h.Peak(0).freq {
			heap.Push(h, idf)
			heap.Pop(h)
		}
	}

	return h.Peak(0).id * h.Peak(1).id * h.Peak(2).id
}
