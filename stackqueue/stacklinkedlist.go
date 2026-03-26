package stackqueue

import "fmt"

// create Stack that is built using linked list
type Stack[T any] struct{
	first *node[T]
	size			int
}

// IsEmpty returns true if Stack is empty
func (s *Stack[T]) IsEmpty() bool{
	return (*s).first == nil
}

// Size returns the size of the Stack
func (s *Stack[T]) Size() int{
	return (*s).size
}

// Peek returns the first element in Stack without removing it
func (s *Stack[T]) Peek() (item T, err error){
	var zero T
	if (*s).IsEmpty(){
		return zero, fmt.Errorf("Peek from empty stack")
	}
	return (*s).first.item, nil
}

// Push adds a new item to the top of the Stack
func (s *Stack[T]) Push(item T) {
	(*s).first = &node[T]{item: item, next: (*s).first}
	(*s).size++
}

// Pop returns the top item and removes it from the Stack
func (s *Stack[T]) Pop() (item T, err error){
	var zero T
	if (*s).IsEmpty(){
		return zero, fmt.Errorf("Pop from empty stack")
	}
	res := (*s).first.item
	(*s).first = (*s).first.next
	(*s).size--
	return res, nil
}