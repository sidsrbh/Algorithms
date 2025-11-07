package generalTree

type GeneralTree[T comparable] struct {
	Root *Node[T]
}

type Node[T comparable] struct {
	Chilren []*Node[T]
	Value   T
}
