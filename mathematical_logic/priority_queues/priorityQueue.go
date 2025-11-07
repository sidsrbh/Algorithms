package main

//=======>>>>> WRONG IMPLEMENTATION! NEEDS Correction <<<================//
type PriorityQueue[T comparable] struct {
	Queue     []T
	Condition func(a T, b T) bool
}

func NewPriorityQueuep[T comparable](cond func(a T, b T) bool) *PriorityQueue[T] {
	return &PriorityQueue[T]{Queue: []T{}, Condition: cond}
}

func (p *PriorityQueue[T]) InsertElement(elem T) {
	p.Queue = append(p.Queue, elem)
	p.Adjust(len(p.Queue)-1, 0, len(p.Queue)-1)

}

func (p *PriorityQueue[T]) Adjust(index int, start int, end int) {
	if start >= end {
		return
	}
	mid := start + (end - start)
	if p.Condition(p.Queue[mid], p.Queue[index]) {
		p.Queue[mid], p.Queue[index] = p.Queue[index], p.Queue[mid]
		p.Adjust(mid, 0, mid-1)
	} else {
		p.Adjust(index, mid+1, len(p.Queue)-1)
	}
}
