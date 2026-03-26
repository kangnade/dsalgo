package stackqueue

// create a node struct for building linked list
type node[T any] struct{
	item T
	next *node[T]
}
