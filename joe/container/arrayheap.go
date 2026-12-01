package container

import (
	"container/heap"
)

type Lesser interface {
	// o must be a Lesser.
	Less(o any) bool
}

func NewArrayHeap[T Lesser]() ArrayHeap[T] {
	return new(arrayHeap[T])
}

type ArrayHeap[T Lesser] interface {
	heap.Interface
	Peak(i int) T
}

type arrayHeap[T Lesser] []T

func (h *arrayHeap[T]) Len() int           { return len(*h) }
func (h *arrayHeap[T]) Swap(i, j int)      { (*h)[i], (*h)[j] = (*h)[j], (*h)[i] }
func (h *arrayHeap[T]) Less(i, j int) bool { return (*h)[i].Less((*h)[j]) }
func (h *arrayHeap[T]) Push(x any) {
	i := x.(T)
	*h = append(*h, i)
}

func (h *arrayHeap[T]) Pop() any {
	i := (*h)[:len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return i
}

func (h *arrayHeap[T]) Peak(i int) T {
	return (*h)[i]
}
