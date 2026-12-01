package day1

import (
	"container/heap"

	"github.com/zakkor/adventofcode-2026/container"
)

type idFreq struct {
	id   int
	freq int
}

func (i idFreq) Less(o any) bool {
	return i.freq < o.(idFreq).freq
}

func p1(ids []int) int {
	var freqs [1000]int
	for _, id := range ids {
		freqs[id]++
	}

	h := container.NewArrayHeap[idFreq]()
	for id, freq := range freqs {
		idf := idFreq{id, freq}

		if h.Len() < 3 {
			heap.Push(h, idf)
			continue
		}

		if idf.freq > h.Peak(0).freq {
			heap.Push(h, idf)
			heap.Pop(h)
		}
	}

	return h.Peak(0).id * h.Peak(1).id * h.Peak(2).id
}
